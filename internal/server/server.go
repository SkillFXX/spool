// Package server expose l'API JSON, le streaming audio et l'interface web.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"spool/internal/cleaner"
	"spool/internal/lyrics"
	"strconv"
	"time"

	"spool/internal/auth"
	"spool/internal/catalog"
	"spool/internal/config"
	"spool/internal/downloader"
	"spool/internal/events"
	"spool/internal/health"
	"spool/internal/library"
	"spool/internal/model"
	"spool/internal/reco"
	"spool/internal/store"
)

type Deps struct {
	Lib     *library.Service
	Reco    *reco.Engine
	Charts  *catalog.Charts
	Hub     *events.Hub
	Health  *health.Checker
	Cleaner *cleaner.Cleaner
	Lyrics  *lyrics.Client
	Cfg     config.Config
	Web     fs.FS
}

type Server struct {
	Deps
	st *store.Store
	dl *downloader.Manager
}

func New(d Deps) http.Handler {
	s := &Server{Deps: d, st: d.Lib.St, dl: d.Lib.DL}
	mux := http.NewServeMux()

	// Authentification (publique)
	mux.HandleFunc("GET /api/auth/me", s.me)
	mux.HandleFunc("POST /api/auth/setup", s.setup)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("POST /api/auth/password", s.user(s.changePassword))

	// Découverte
	mux.HandleFunc("GET /api/home", s.user(s.home))
	mux.HandleFunc("GET /api/search", s.user(s.search))
	mux.HandleFunc("GET /api/charts", s.user(s.chartList))
	mux.HandleFunc("GET /api/chart", s.user(s.chartTracks))
	mux.HandleFunc("POST /api/chart/save", s.user(s.chartSave))
	mux.HandleFunc("GET /api/artists/{id}", s.user(s.artist))
	mux.HandleFunc("GET /api/albums/{id}", s.user(s.album))

	// Morceaux
	mux.HandleFunc("GET /api/liked", s.user(s.liked))
	mux.HandleFunc("GET /api/tracks/{ref}", s.user(s.track))
	mux.HandleFunc("POST /api/tracks/{ref}/play", s.user(s.play))
	mux.HandleFunc("POST /api/tracks/{ref}/prefetch", s.user(s.prefetch))
	mux.HandleFunc("POST /api/tracks/{ref}/like", s.user(s.like(true)))
	mux.HandleFunc("DELETE /api/tracks/{ref}/like", s.user(s.like(false)))
	mux.HandleFunc("POST /api/tracks/{ref}/retry", s.user(s.retry))
	mux.HandleFunc("POST /api/tracks/{ref}/source", s.user(s.setSource))
	mux.HandleFunc("GET /api/tracks/{ref}/next", s.user(s.next))
	mux.HandleFunc("GET /api/tracks/{ref}/lyrics", s.user(s.lyrics))
	mux.HandleFunc("GET /api/stream/{id}", s.user(s.stream))
	mux.HandleFunc("GET /api/cover/{id}", s.user(s.cover))

	// Playlists (chaque compte a les siennes)
	mux.HandleFunc("GET /api/playlists", s.user(s.playlists))
	mux.HandleFunc("POST /api/playlists", s.user(s.createPlaylist))
	mux.HandleFunc("GET /api/playlists/{id}", s.user(s.playlist))
	mux.HandleFunc("PATCH /api/playlists/{id}", s.user(s.renamePlaylist))
	mux.HandleFunc("DELETE /api/playlists/{id}", s.user(s.deletePlaylist))
	mux.HandleFunc("POST /api/playlists/{id}/tracks", s.user(s.addToPlaylist))
	mux.HandleFunc("DELETE /api/playlists/{id}/tracks/{ref}", s.user(s.removeFromPlaylist))

	mux.HandleFunc("GET /api/events", s.user(s.sse))

	// Administration
	mux.HandleFunc("GET /api/admin/health", s.admin(s.adminHealth))
	mux.HandleFunc("GET /api/admin/library", s.admin(s.adminLibrary))
	mux.HandleFunc("DELETE /api/admin/tracks/{id}", s.admin(s.adminDeleteTrack))
	mux.HandleFunc("GET /api/admin/gc", s.admin(s.adminGC))
	mux.HandleFunc("PUT /api/admin/gc", s.admin(s.adminGCSave))
	mux.HandleFunc("POST /api/admin/gc/run", s.admin(s.adminGCRun))
	mux.HandleFunc("GET /api/admin/users", s.admin(s.adminUsers))
	mux.HandleFunc("POST /api/admin/users", s.admin(s.adminCreateUser))
	mux.HandleFunc("PATCH /api/admin/users/{id}", s.admin(s.adminUpdateUser))
	mux.HandleFunc("DELETE /api/admin/users/{id}", s.admin(s.adminDeleteUser))

	mux.Handle("/", http.FileServerFS(d.Web))
	go s.purgeSessions()
	return logRequests(mux)
}

func (s *Server) purgeSessions() {
	for {
		s.st.PurgeSessions()
		time.Sleep(6 * time.Hour)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		next.ServeHTTP(w, r)
		if d := time.Since(t0); d > time.Second && r.URL.Path != "/api/events" && r.URL.Path != "/api/admin/health" {
			slog.Warn("requête lente", "path", r.URL.Path, "durée", d.Round(time.Millisecond))
		}
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, err error) {
	http.Error(w, err.Error(), code)
}

func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

var _ = auth.MinPassword

// ---- vues par compte : un morceau est "liké" ou non selon qui regarde ----

// TrackDTO est la forme d'un morceau côté interface.
type TrackDTO struct {
	ID       int64  `json:"id,omitempty"` // id local ; 0 si pas encore en base
	Ref      string `json:"ref"`          // à renvoyer à l'API : "42" ou "dz:123"
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	ArtistID int64  `json:"artistId,omitempty"`
	Album    string `json:"album,omitempty"`
	Year     int    `json:"year,omitempty"`
	Duration int    `json:"duration"`
	BPM      int    `json:"bpm,omitempty"`
	Cover    string `json:"cover,omitempty"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	Liked    bool   `json:"liked,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type view struct {
	s     *Server
	u     *store.User
	liked map[int64]bool
}

func (s *Server) view(r *http.Request) *view {
	u := userOf(r)
	return &view{s: s, u: u, liked: s.st.LikedSet(u.ID)}
}

func (v *view) dto(t *model.Track) TrackDTO {
	cover := t.CoverURL
	if t.CoverPath != "" {
		cover = "/api/cover/" + strconv.FormatInt(t.ID, 10)
	}
	return TrackDTO{ID: t.ID, Ref: strconv.FormatInt(t.ID, 10), Title: t.Title, Artist: t.Artist, ArtistID: t.ArtistDZID,
		Album: t.Album, Year: t.Year, Duration: t.Duration, BPM: t.BPM, Cover: cover, Status: t.Status, Error: t.Error,
		Liked: v.liked[t.ID]}
}

func (v *view) dtos(ts []*model.Track) []TrackDTO {
	out := make([]TrackDTO, 0, len(ts))
	for _, t := range ts {
		out = append(out, v.dto(t))
	}
	return out
}

// meta présente un morceau du catalogue : s'il est déjà en base on renvoie sa vraie fiche.
func (v *view) meta(m model.Meta, reason string) TrackDTO {
	if m.DZID != 0 {
		if t, _ := v.s.st.ByDZ(m.DZID); t != nil {
			d := v.dto(t)
			d.Reason = reason
			return d
		}
	}
	return TrackDTO{Ref: "dz:" + strconv.FormatInt(m.DZID, 10), Title: m.Title, Artist: m.Artist, ArtistID: m.ArtistDZID,
		Album: m.Album, Year: m.Year, Duration: m.Duration, BPM: m.BPM, Cover: m.CoverURL, Status: model.StatusMissing, Reason: reason}
}

func (v *view) metas(ms []model.Meta) []TrackDTO {
	out := make([]TrackDTO, 0, len(ms))
	for _, m := range ms {
		out = append(out, v.meta(m, ""))
	}
	return out
}

func (v *view) cands(cs []reco.Candidate) []TrackDTO {
	out := make([]TrackDTO, 0, len(cs))
	for _, c := range cs {
		out = append(out, v.meta(c.Meta, c.Reason))
	}
	return out
}

// prefetchRecommendations prépare en tâche de fond les prochains morceaux probables :
// ils seront déjà téléchargés quand l'utilisateur y arrivera.
func (s *Server) prefetchRecommendations(uid int64, seed *model.Track, n int) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cands, err := s.Reco.Next(ctx, uid, seed, n)
	if err != nil {
		return
	}
	for _, c := range cands {
		if t, err := s.Lib.Ensure(ctx, c.Meta); err == nil && t != nil {
			s.dl.Enqueue(t.ID, downloader.PrioNext)
		}
	}
}
