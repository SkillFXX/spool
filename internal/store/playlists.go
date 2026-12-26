package store

import (
	"database/sql"
	"errors"
	"time"

	"spool/internal/model"
)

type Playlist struct {
	ID          int64
	Name        string
	Kind        string // user | chart | mix
	UserID      int64  // propriétaire ; 0 = playlist partagée (classements automatiques)
	Description string
	UpdatedAt   int64
	Count       int
}

func (s *Store) CreatePlaylist(uid int64, name, kind, desc string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO playlists(user_id, name, kind, description, updated_at) VALUES(?,?,?,?,?)`, uid, name, kind, desc, time.Now().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// PlaylistByName retrouve une playlist automatique (chart, mix) pour la mettre à jour au lieu de la dupliquer.
func (s *Store) PlaylistByName(uid int64, kind, name string) (*Playlist, error) {
	p, err := scanPlaylist(s.db.QueryRow(playlistSelect+` WHERE p.user_id=? AND p.kind=? AND p.name=? GROUP BY p.id`, uid, kind, name))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

const playlistSelect = `SELECT p.id, p.name, p.kind, p.description, p.updated_at, p.user_id, COUNT(pt.track_id)
	FROM playlists p LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id`

func scanPlaylist(r scanner) (*Playlist, error) {
	var p Playlist
	err := r.Scan(&p.ID, &p.Name, &p.Kind, &p.Description, &p.UpdatedAt, &p.UserID, &p.Count)
	return &p, err
}

// Playlists : celles du compte, plus les playlists partagées.
func (s *Store) Playlists(uid int64) ([]*Playlist, error) {
	rows, err := s.db.Query(playlistSelect+` WHERE p.user_id IN (0, ?) GROUP BY p.id ORDER BY p.kind='user' DESC, p.name COLLATE NOCASE`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Playlist
	for rows.Next() {
		p, err := scanPlaylist(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Playlist(id int64) (*Playlist, []*model.Track, error) {
	p, err := scanPlaylist(s.db.QueryRow(playlistSelect+` WHERE p.id=? GROUP BY p.id`, id))
	if err != nil {
		return nil, nil, err
	}
	tracks, err := s.many(`SELECT `+trackCols+` FROM tracks t JOIN playlist_tracks pt ON pt.track_id=t.id
		WHERE pt.playlist_id=? ORDER BY pt.position`, id)
	return p, tracks, err
}

// PlaylistCover renvoie la pochette du premier morceau qui en a une (sert d'image à la playlist).
func (s *Store) PlaylistCover(id int64) string {
	var c string
	s.db.QueryRow(`SELECT t.cover_url FROM playlist_tracks pt JOIN tracks t ON t.id=pt.track_id
		WHERE pt.playlist_id=? AND t.cover_url!='' ORDER BY pt.position LIMIT 1`, id).Scan(&c)
	return c
}

func (s *Store) AddToPlaylist(pid, tid int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position)
		VALUES(?, ?, COALESCE((SELECT MAX(position)+1 FROM playlist_tracks WHERE playlist_id=?), 0))`, pid, tid, pid)
	if err == nil {
		_, err = s.db.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, time.Now().Unix(), pid)
	}
	return err
}

func (s *Store) RemoveFromPlaylist(pid, tid int64) error {
	_, err := s.db.Exec(`DELETE FROM playlist_tracks WHERE playlist_id=? AND track_id=?`, pid, tid)
	return err
}

func (s *Store) DeletePlaylist(id int64) error {
	_, err := s.db.Exec(`DELETE FROM playlists WHERE id=?`, id)
	return err
}

func (s *Store) RenamePlaylist(id int64, name string) error {
	_, err := s.db.Exec(`UPDATE playlists SET name=?, updated_at=? WHERE id=?`, name, time.Now().Unix(), id)
	return err
}

// ReplacePlaylistTracks remplace tout le contenu (playlists automatiques rafraîchies).
func (s *Store) ReplacePlaylistTracks(pid int64, ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE playlist_id=?`, pid); err != nil {
		return err
	}
	for i, id := range ids {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position) VALUES(?,?,?)`, pid, id, i); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE playlists SET updated_at=? WHERE id=?`, time.Now().Unix(), pid); err != nil {
		return err
	}
	return tx.Commit()
}
