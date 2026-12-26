package store

import (
	"database/sql"
	"errors"
	"time"

	"spool/internal/model"
)

type User struct {
	ID        int64
	Username  string
	Role      string // admin | user
	CreatedAt int64
}

func (u *User) IsAdmin() bool { return u != nil && u.Role == "admin" }

type UserStats struct {
	User
	Playlists int
	Likes     int
	Plays     int
}

var ErrExists = errors.New("ce nom d'utilisateur existe déjà")

func (s *Store) UserCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) AdminCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role='admin'`).Scan(&n)
	return n, err
}

func (s *Store) CreateUser(username, passHash, role string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO users(username, pass_hash, role, created_at) VALUES(?,?,?,?)`, username, passHash, role, time.Now().Unix())
	if err != nil {
		if exists, _ := s.userExists(username); exists {
			return 0, ErrExists
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) userExists(username string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username=?`, username).Scan(&n)
	return n > 0, err
}

// UserByName renvoie l'utilisateur et son hash de mot de passe, ou (nil, "", nil) s'il n'existe pas.
func (s *Store) UserByName(username string) (*User, string, error) {
	var u User
	var hash string
	err := s.db.QueryRow(`SELECT id, username, role, created_at, pass_hash FROM users WHERE username=?`, username).
		Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	}
	return &u, hash, err
}

func (s *Store) UserByID(id int64) (*User, error) {
	var u User
	err := s.db.QueryRow(`SELECT id, username, role, created_at FROM users WHERE id=?`, id).Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

// Users liste les comptes avec leur activité (pour l'administration).
func (s *Store) Users() ([]UserStats, error) {
	rows, err := s.db.Query(`SELECT u.id, u.username, u.role, u.created_at,
		(SELECT COUNT(*) FROM playlists WHERE user_id=u.id),
		(SELECT COUNT(*) FROM likes WHERE user_id=u.id),
		(SELECT COUNT(*) FROM plays WHERE user_id=u.id)
		FROM users u ORDER BY u.created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserStats
	for rows.Next() {
		var u UserStats
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt, &u.Playlists, &u.Likes, &u.Plays); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) SetUserRole(id int64, role string) error {
	_, err := s.db.Exec(`UPDATE users SET role=? WHERE id=?`, role, id)
	return err
}

// SetUserPassword change le mot de passe et déconnecte le compte partout.
func (s *Store) SetUserPassword(id int64, passHash string) error {
	if _, err := s.db.Exec(`UPDATE users SET pass_hash=? WHERE id=?`, passHash, id); err != nil {
		return err
	}
	return s.DeleteUserSessions(id)
}

// DeleteUser supprime le compte et tout ce qui lui appartient (playlists, historique, likes, sessions).
func (s *Store) DeleteUser(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM playlists WHERE user_id=?`, // playlist_tracks suit en cascade
		`DELETE FROM plays WHERE user_id=?`,
		`DELETE FROM users WHERE id=?`, // likes et sessions suivent en cascade
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AdoptLegacyData rattache à un compte les données créées avant l'arrivée des comptes
// (playlists, likes et historique de la base d'origine). Appelé à la création de l'administrateur.
func (s *Store) AdoptLegacyData(uid int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`UPDATE playlists SET user_id=? WHERE user_id=0 AND kind='user'`,
		`UPDATE plays SET user_id=? WHERE user_id=0`,
		`INSERT OR IGNORE INTO likes(user_id, track_id, created_at) SELECT ?, id, added_at FROM tracks WHERE liked=1`,
	} {
		if _, err := tx.Exec(q, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- sessions ----

func (s *Store) CreateSession(tokenHash string, uid int64, expires time.Time) error {
	_, err := s.db.Exec(`INSERT INTO sessions(token_hash, user_id, expires_at) VALUES(?,?,?)`, tokenHash, uid, expires.Unix())
	return err
}

func (s *Store) SessionUser(tokenHash string) (*User, error) {
	var u User
	err := s.db.QueryRow(`SELECT u.id, u.username, u.role, u.created_at FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash=? AND s.expires_at > ?`, tokenHash, time.Now().Unix()).Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, tokenHash)
	return err
}

func (s *Store) DeleteUserSessions(uid int64) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id=?`, uid)
	return err
}

func (s *Store) PurgeSessions() {
	s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().Unix())
}

// ---- administration de la bibliothèque ----

// ReadyTracks : tous les morceaux téléchargés.
func (s *Store) ReadyTracks() ([]*model.Track, error) {
	return s.many(`SELECT ` + trackCols + ` FROM tracks WHERE status='ready' ORDER BY artist COLLATE NOCASE, title COLLATE NOCASE`)
}

// FileUsers compte les morceaux qui pointent vers ce fichier (une même source peut être partagée).
func (s *Store) FileUsers(path string) int {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM tracks WHERE file_path=? AND status='ready'`, path).Scan(&n)
	return n
}

// ClearFile oublie le fichier d'un morceau : il redevient téléchargeable à la demande.
func (s *Store) ClearFile(id int64) error {
	_, err := s.db.Exec(`UPDATE tracks SET status='missing', file_path='', source_id='', source_url='', error='' WHERE id=?`, id)
	return err
}

// Counts : chiffres globaux pour l'administration.
func (s *Store) Counts() (tracks, ready, playlists int) {
	s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(status='ready'),0) FROM tracks`).Scan(&tracks, &ready)
	s.db.QueryRow(`SELECT COUNT(*) FROM playlists`).Scan(&playlists)
	return
}

func (s *Store) Ping() error { return s.db.Ping() }

// ---- réglages (clé/valeur) ----

func (s *Store) Setting(key, def string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// EvictionCandidates : morceaux téléchargés qu'on peut supprimer, du plus délaissé au plus récent.
// Ordre : écouté il y a le plus longtemps (jamais écouté : date d'ajout), puis le moins écouté.
// Ceux utilisés après `notAfter` (secondes Unix) sont épargnés, de même que les likés et ceux des playlists
// personnelles si demandé.
func (s *Store) EvictionCandidates(keepLiked, keepPlaylists bool, notAfter int64) ([]*model.Track, error) {
	q := `SELECT ` + trackCols + ` FROM tracks WHERE status='ready' AND file_path<>''
		AND COALESCE(NULLIF(last_played,0), added_at) < ?`
	if keepLiked {
		q += ` AND id NOT IN (SELECT track_id FROM likes)`
	}
	if keepPlaylists {
		q += ` AND id NOT IN (SELECT pt.track_id FROM playlist_tracks pt JOIN playlists p ON p.id=pt.playlist_id WHERE p.kind='user')`
	}
	q += ` ORDER BY COALESCE(NULLIF(last_played,0), added_at) ASC, play_count ASC`
	return s.many(q, notAfter)
}

// Exec exécute une requête d'entretien (utilisé surtout par les tests).
func (s *Store) Exec(query string, args ...any) error {
	_, err := s.db.Exec(query, args...)
	return err
}

// ---- paroles (cache) ----

type StoredLyrics struct {
	Found, Instrumental bool
	Synced, Plain       string
	FetchedAt           int64
}

// Lyrics renvoie les paroles gardées pour un titre (ok = false si jamais cherchées).
func (s *Store) Lyrics(trackID int64) (l StoredLyrics, ok bool) {
	err := s.db.QueryRow(`SELECT found, instrumental, synced, plain, fetched_at FROM lyrics WHERE track_id=?`, trackID).
		Scan(&l.Found, &l.Instrumental, &l.Synced, &l.Plain, &l.FetchedAt)
	return l, err == nil
}

func (s *Store) SaveLyrics(trackID int64, l StoredLyrics) error {
	_, err := s.db.Exec(`INSERT INTO lyrics(track_id, found, instrumental, synced, plain, fetched_at) VALUES(?,?,?,?,?,?)
		ON CONFLICT(track_id) DO UPDATE SET found=excluded.found, instrumental=excluded.instrumental,
		synced=excluded.synced, plain=excluded.plain, fetched_at=excluded.fetched_at`,
		trackID, l.Found, l.Instrumental, l.Synced, l.Plain, time.Now().Unix())
	return err
}

// RemoveSharedCharts supprime, une seule fois, les playlists de classement que les anciennes versions créaient
// automatiquement pour tout le monde. Un classement s'ajoute désormais à la bibliothèque à la demande.
func (s *Store) RemoveSharedCharts() {
	if s.Setting("shared_charts_removed", "0") == "1" {
		return
	}
	if _, err := s.db.Exec(`DELETE FROM playlists WHERE user_id=0 AND kind='chart'`); err == nil {
		_ = s.SetSetting("shared_charts_removed", "1")
	}
}
