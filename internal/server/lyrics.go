package server

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/sync/singleflight"

	"spool/internal/lyrics"
	"spool/internal/store"
)

// Un titre sans paroles chez LRCLIB n'est pas recherché à chaque écoute : on réessaie au bout d'une semaine
// (quelqu'un a pu les ajouter entre-temps).
const lyricsRetry = 7 * 24 * time.Hour

var lyricsFlight singleflight.Group

type lyricsDTO struct {
	Found        bool          `json:"found"`
	Instrumental bool          `json:"instrumental"`
	Synced       []lyrics.Line `json:"synced,omitempty"`
	Plain        string        `json:"plain,omitempty"`
	Error        string        `json:"error,omitempty"`
}

func toLyricsDTO(l store.StoredLyrics) lyricsDTO {
	d := lyricsDTO{Found: l.Found, Instrumental: l.Instrumental, Plain: l.Plain}
	if l.Synced != "" {
		d.Synced = lyrics.ParseLRC(l.Synced)
	}
	return d
}

// GET /api/tracks/{ref}/lyrics : paroles du titre, depuis le cache ou LRCLIB.
func (s *Server) lyrics(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	if l, ok := s.st.Lyrics(t.ID); ok && (l.Found || time.Since(time.Unix(l.FetchedAt, 0)) < lyricsRetry) {
		writeJSON(w, toLyricsDTO(l))
		return
	}
	v, _, _ := lyricsFlight.Do(t.Key, func() (any, error) {
		// Détaché de la requête : si l'utilisateur change de titre, la recherche aboutit quand même et reste en cache.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Second)
		defer cancel()
		res, err := s.Lyrics.Find(ctx, t.Artist, t.Title, t.Album, t.Duration)
		if err != nil {
			return lyricsDTO{Error: "LRCLIB ne répond pas"}, nil // pas mis en cache : on réessaiera
		}
		l := store.StoredLyrics{Found: res.Found, Instrumental: res.Instrumental, Synced: res.SyncedLRC, Plain: res.Plain}
		_ = s.st.SaveLyrics(t.ID, l)
		return toLyricsDTO(l), nil
	})
	writeJSON(w, v)
}
