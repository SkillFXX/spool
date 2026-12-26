// Package store gère la base SQLite (un seul fichier, aucune dépendance CGO).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"spool/internal/match"
	"spool/internal/model"
)

const schema = `
CREATE TABLE IF NOT EXISTS tracks (
	id           INTEGER PRIMARY KEY,
	dz_id        INTEGER UNIQUE,
	isrc         TEXT NOT NULL DEFAULT '',
	key          TEXT NOT NULL UNIQUE,
	title        TEXT NOT NULL,
	artist       TEXT NOT NULL,
	artist_dz_id INTEGER NOT NULL DEFAULT 0,
	album        TEXT NOT NULL DEFAULT '',
	year         INTEGER NOT NULL DEFAULT 0,
	duration     INTEGER NOT NULL DEFAULT 0,
	bpm          INTEGER NOT NULL DEFAULT 0,
	cover_url    TEXT NOT NULL DEFAULT '',
	cover_path   TEXT NOT NULL DEFAULT '',
	file_path    TEXT NOT NULL DEFAULT '',
	source_id    TEXT NOT NULL DEFAULT '',
	source_url   TEXT NOT NULL DEFAULT '',
	status       TEXT NOT NULL DEFAULT 'missing',
	error        TEXT NOT NULL DEFAULT '',
	attempts     INTEGER NOT NULL DEFAULT 0,
	liked        INTEGER NOT NULL DEFAULT 0, -- ancien champ global, remplacé par la table likes (conservé pour la migration)
	play_count   INTEGER NOT NULL DEFAULT 0,
	last_played  INTEGER NOT NULL DEFAULT 0,
	added_at     INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS tracks_isrc   ON tracks(isrc) WHERE isrc != '';
CREATE INDEX IF NOT EXISTS tracks_source ON tracks(source_id) WHERE source_id != '';
CREATE INDEX IF NOT EXISTS tracks_status ON tracks(status);

CREATE TABLE IF NOT EXISTS lyrics (
	track_id     INTEGER PRIMARY KEY REFERENCES tracks(id) ON DELETE CASCADE,
	found        INTEGER NOT NULL,
	instrumental INTEGER NOT NULL DEFAULT 0,
	synced       TEXT NOT NULL DEFAULT '',
	plain        TEXT NOT NULL DEFAULT '',
	fetched_at   INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS playlists (
	id          INTEGER PRIMARY KEY,
	name        TEXT NOT NULL,
	kind        TEXT NOT NULL DEFAULT 'user', -- user | chart | mix
	description TEXT NOT NULL DEFAULT '',
	updated_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS playlist_tracks (
	playlist_id INTEGER NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
	track_id    INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	position    INTEGER NOT NULL,
	PRIMARY KEY (playlist_id, track_id)
);
CREATE TABLE IF NOT EXISTS users (
	id         INTEGER PRIMARY KEY,
	username   TEXT NOT NULL UNIQUE COLLATE NOCASE,
	pass_hash  TEXT NOT NULL,
	role       TEXT NOT NULL DEFAULT 'user', -- admin | user
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS likes (
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	track_id   INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	created_at INTEGER NOT NULL,
	PRIMARY KEY (user_id, track_id)
);
-- Historique d'écoute : sert aux recommandations ("après A, tu écoutes souvent B").
CREATE TABLE IF NOT EXISTS plays (
	id            INTEGER PRIMARY KEY,
	track_id      INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
	prev_track_id INTEGER NOT NULL DEFAULT 0,
	played_at     INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS plays_prev ON plays(prev_track_id);
`

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	s := &Store{db: db}
	if err := s.migrate(path); err != nil {
		return nil, err
	}
	return s, nil
}

// migrate crée le schéma et fait évoluer une base existante sans rien perdre.
// Avant la première migration d'une base qui contient déjà des données, une copie est sauvegardée.
func (s *Store) migrate(path string) error {
	legacy, _ := s.hasTable("tracks")
	needsColumns, _ := s.missingColumn("playlists", "user_id")
	if legacy && needsColumns {
		if err := copyFile(path, path+".bak-avant-comptes"); err != nil {
			return fmt.Errorf("sauvegarde avant migration impossible : %w", err)
		}
	}
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	for _, c := range [][3]string{
		{"playlists", "user_id", "INTEGER NOT NULL DEFAULT 0"}, // 0 = playlist partagée (classements automatiques)
		{"plays", "user_id", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if missing, err := s.missingColumn(c[0], c[1]); err != nil {
			return err
		} else if missing {
			if _, err := s.db.Exec("ALTER TABLE " + c[0] + " ADD COLUMN " + c[1] + " " + c[2]); err != nil {
				return err
			}
		}
	}
	_, err := s.db.Exec(`CREATE INDEX IF NOT EXISTS plays_user ON plays(user_id, played_at)`)
	return err
}

func (s *Store) hasTable(name string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n)
	return n > 0, err
}

func (s *Store) missingColumn(table, col string) (bool, error) {
	rows, err := s.db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return false, err
		}
		if n == col {
			return false, nil
		}
	}
	return true, rows.Err()
}

func copyFile(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return nil // déjà sauvegardée
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func (s *Store) Close() error { return s.db.Close() }

const trackCols = `id, COALESCE(dz_id,0), isrc, key, title, artist, artist_dz_id, album, year, duration, bpm,
	cover_url, cover_path, file_path, source_id, source_url, status, error, attempts, play_count, last_played, added_at`

type scanner interface{ Scan(...any) error }

func scanTrack(r scanner) (*model.Track, error) {
	var t model.Track
	err := r.Scan(&t.ID, &t.DZID, &t.ISRC, &t.Key, &t.Title, &t.Artist, &t.ArtistDZID, &t.Album, &t.Year,
		&t.Duration, &t.BPM, &t.CoverURL, &t.CoverPath, &t.FilePath, &t.SourceID, &t.SourceURL, &t.Status,
		&t.Error, &t.Attempts, &t.PlayCount, &t.LastPlayed, &t.AddedAt)
	return &t, err
}

// one renvoie un morceau, ou (nil, nil) s'il n'existe pas.
func (s *Store) one(where string, args ...any) (*model.Track, error) {
	t, err := scanTrack(s.db.QueryRow(`SELECT `+trackCols+` FROM tracks `+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (s *Store) many(query string, args ...any) ([]*model.Track, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Track
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) Track(id int64) (*model.Track, error)   { return s.one(`WHERE id=?`, id) }
func (s *Store) ByDZ(dz int64) (*model.Track, error)    { return s.one(`WHERE dz_id=?`, dz) }
func (s *Store) ByKey(key string) (*model.Track, error) { return s.one(`WHERE key=?`, key) }

// ReadyBySource retrouve un morceau déjà téléchargé depuis la même source (évite un 2e téléchargement).
func (s *Store) ReadyBySource(sourceID string) (*model.Track, error) {
	return s.one(`WHERE source_id=? AND status='ready' LIMIT 1`, sourceID)
}

func nullID(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// find cherche un morceau par DZID, puis ISRC, puis clé normalisée.
func (s *Store) find(dz int64, isrc, key string) (*model.Track, error) {
	if dz != 0 {
		if t, err := s.ByDZ(dz); t != nil || err != nil {
			return t, err
		}
	}
	if isrc != "" {
		if t, err := s.one(`WHERE isrc=? LIMIT 1`, isrc); t != nil || err != nil {
			return t, err
		}
	}
	return s.ByKey(key)
}

// UpsertMeta enregistre un morceau du catalogue, ou complète celui qui existe déjà.
// C'est le point unique de dédoublonnage : même DZID, même ISRC ou même clé = même ligne.
func (s *Store) UpsertMeta(m model.Meta) (*model.Track, error) {
	key := match.Key(m.Artist, m.Title)
	t, err := s.find(m.DZID, m.ISRC, key)
	if err != nil {
		return nil, err
	}
	if t == nil {
		_, err = s.db.Exec(`INSERT INTO tracks(dz_id,isrc,key,title,artist,artist_dz_id,album,year,duration,bpm,cover_url,added_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
			nullID(m.DZID), m.ISRC, key, m.Title, m.Artist, m.ArtistDZID, m.Album, m.Year, m.Duration, m.BPM, m.CoverURL, time.Now().Unix())
		if err != nil {
			return nil, err
		}
		return s.find(m.DZID, m.ISRC, key)
	}
	_, err = s.db.Exec(`UPDATE tracks SET
		dz_id = COALESCE(dz_id, ?),
		isrc = CASE WHEN isrc='' THEN ? ELSE isrc END,
		artist_dz_id = CASE WHEN artist_dz_id=0 THEN ? ELSE artist_dz_id END,
		album = CASE WHEN album='' THEN ? ELSE album END,
		year = CASE WHEN year=0 THEN ? ELSE year END,
		duration = CASE WHEN duration=0 THEN ? ELSE duration END,
		bpm = CASE WHEN bpm=0 THEN ? ELSE bpm END,
		cover_url = CASE WHEN cover_url='' THEN ? ELSE cover_url END
		WHERE id=?`, nullID(m.DZID), m.ISRC, m.ArtistDZID, m.Album, m.Year, m.Duration, m.BPM, m.CoverURL, t.ID)
	if err != nil {
		return nil, err
	}
	return s.Track(t.ID)
}

// ---- cycle de vie du téléchargement ----

func (s *Store) SetStatus(id int64, status string) error {
	_, err := s.db.Exec(`UPDATE tracks SET status=?, error='' WHERE id=?`, status, id)
	return err
}

func (s *Store) SetFailed(id int64, msg string) error {
	_, err := s.db.Exec(`UPDATE tracks SET status='failed', error=?, attempts=attempts+1 WHERE id=?`, msg, id)
	return err
}

func (s *Store) SetSource(id int64, sourceID, url string) error {
	_, err := s.db.Exec(`UPDATE tracks SET source_id=?, source_url=? WHERE id=?`, sourceID, url, id)
	return err
}

// ResetSource oublie la source choisie (utile pour retenter une résolution propre).
func (s *Store) ResetSource(id int64) error {
	_, err := s.db.Exec(`UPDATE tracks SET source_id='', source_url='', error='' WHERE id=?`, id)
	return err
}

func (s *Store) MarkReady(id int64, file, coverPath string) error {
	_, err := s.db.Exec(`UPDATE tracks SET status='ready', error='', file_path=?, cover_path=CASE WHEN ?!='' THEN ? ELSE cover_path END WHERE id=?`,
		file, coverPath, coverPath, id)
	return err
}

// Interrupted renvoie les morceaux restés en file ou en cours lors d'un arrêt.
func (s *Store) Interrupted() ([]*model.Track, error) {
	return s.many(`SELECT ` + trackCols + ` FROM tracks WHERE status IN ('queued','downloading')`)
}

// ---- bibliothèque ----

// Library liste les morceaux téléchargés ou likés par ce compte, filtrés par texte.
func (s *Store) Library(uid int64, q string, limit, offset int) ([]*model.Track, error) {
	like := "%" + q + "%"
	return s.many(`SELECT `+trackCols+` FROM tracks
		WHERE (status='ready' OR id IN (SELECT track_id FROM likes WHERE user_id=?))
		AND (title LIKE ? OR artist LIKE ? OR album LIKE ?)
		ORDER BY artist COLLATE NOCASE, album COLLATE NOCASE, title COLLATE NOCASE LIMIT ? OFFSET ?`,
		uid, like, like, like, limit, offset)
}

// Liked : titres likés par ce compte, le plus récent d'abord.
func (s *Store) Liked(uid int64) ([]*model.Track, error) {
	return s.many(`SELECT `+trackCols+` FROM tracks
		JOIN (SELECT track_id AS tid, created_at AS ca FROM likes WHERE user_id=?) l ON l.tid = tracks.id
		ORDER BY l.ca DESC`, uid)
}

// LikedSet : ensemble des ids likés par ce compte (pour marquer les listes en une requête).
func (s *Store) LikedSet(uid int64) map[int64]bool {
	set := map[int64]bool{}
	rows, err := s.db.Query(`SELECT track_id FROM likes WHERE user_id=?`, uid)
	if err != nil {
		return set
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			set[id] = true
		}
	}
	return set
}

func (s *Store) SetLike(uid, tid int64, liked bool) error {
	var err error
	if liked {
		_, err = s.db.Exec(`INSERT OR IGNORE INTO likes(user_id, track_id, created_at) VALUES(?,?,?)`, uid, tid, time.Now().Unix())
	} else {
		_, err = s.db.Exec(`DELETE FROM likes WHERE user_id=? AND track_id=?`, uid, tid)
	}
	return err
}

func (s *Store) Failed() ([]*model.Track, error) {
	return s.many(`SELECT ` + trackCols + ` FROM tracks WHERE status='failed' ORDER BY added_at DESC LIMIT 200`)
}

// Active renvoie ce qui est en cours ou en attente de téléchargement.
func (s *Store) Active() ([]*model.Track, error) {
	return s.many(`SELECT ` + trackCols + ` FROM tracks WHERE status IN ('queued','downloading') ORDER BY status DESC, added_at`)
}

// ---- historique d'écoute ----

func (s *Store) RecordPlay(uid, id, prev int64) error {
	now := time.Now().Unix()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO plays(user_id, track_id, prev_track_id, played_at) VALUES(?,?,?,?)`, uid, id, prev, now); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE tracks SET play_count=play_count+1, last_played=? WHERE id=?`, now, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecentPlays(uid int64, n int) ([]*model.Track, error) {
	return s.many(`SELECT `+trackCols+` FROM tracks
		JOIN (SELECT track_id AS tid, MAX(played_at) AS lp FROM plays WHERE user_id=? GROUP BY track_id ORDER BY lp DESC LIMIT ?) r
		ON r.tid = tracks.id ORDER BY r.lp DESC`, uid, n)
}

type ArtistStat struct {
	Name  string
	DZID  int64
	Plays int
}

// TopArtists classe les artistes les plus écoutés par ce compte.
func (s *Store) TopArtists(uid int64, n int) ([]ArtistStat, error) {
	rows, err := s.db.Query(`SELECT t.artist, MAX(t.artist_dz_id), COUNT(*) FROM plays p JOIN tracks t ON t.id = p.track_id
		WHERE p.user_id=? AND t.artist_dz_id!=0 GROUP BY t.artist ORDER BY 3 DESC LIMIT ?`, uid, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ArtistStat
	for rows.Next() {
		var a ArtistStat
		if err := rows.Scan(&a.Name, &a.DZID, &a.Plays); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type Follower struct {
	Track *model.Track
	Count int
}

// Followers renvoie les morceaux écoutés juste après `id`, du plus fréquent au moins fréquent.
func (s *Store) Followers(id int64, n int) ([]Follower, error) {
	rows, err := s.db.Query(`SELECT track_id, COUNT(*) FROM plays WHERE prev_track_id=? GROUP BY track_id ORDER BY 2 DESC LIMIT ?`, id, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Follower
	for rows.Next() {
		var tid int64
		var c int
		if err := rows.Scan(&tid, &c); err != nil {
			return nil, err
		}
		if t, _ := s.Track(tid); t != nil {
			out = append(out, Follower{t, c})
		}
	}
	return out, rows.Err()
}
