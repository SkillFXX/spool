package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"spool/internal/catalog"
	"spool/internal/downloader"
	"spool/internal/match"
	"spool/internal/model"
	"spool/internal/store"
)

// ---- découverte ----

type section struct {
	Title    string     `json:"title"`
	Subtitle string     `json:"subtitle,omitempty"`
	Tracks   []TrackDTO `json:"tracks"`
}

type artistDTO struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
	Fans    int    `json:"fans,omitempty"`
}

func artistDTOs(as []catalog.ArtistInfo) []artistDTO {
	out := make([]artistDTO, 0, len(as))
	for _, a := range as {
		out = append(out, artistDTO{a.ID, a.Name, a.Picture, a.Fans})
	}
	return out
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	ctx, v := r.Context(), s.view(r)
	var out []section

	recent, _ := s.st.RecentPlays(v.u.ID, 12)
	if len(recent) > 0 {
		out = append(out, section{Title: "Reprendre", Tracks: v.dtos(recent)})
		if cands, err := s.Reco.Next(ctx, v.u.ID, recent[0], 10); err == nil {
			out = append(out, section{Title: "Parce que tu as écouté " + recent[0].Title, Subtitle: recent[0].Artist, Tracks: v.cands(cands)})
		}
	}
	if mix, _ := s.Reco.DailyMix(ctx, v.u.ID, 20); len(mix) > 0 {
		out = append(out, section{Title: "Ton mix du jour", Subtitle: "Calculé d'après tes écoutes", Tracks: v.cands(mix)})
	}
	for _, ch := range s.Charts.Defaults() {
		if tracks, err := s.Charts.Tracks(ctx, ch.ID, 12); err == nil {
			out = append(out, section{Title: ch.Name, Tracks: v.metas(tracks)})
			break // un seul classement sur l'accueil, les autres sont dans la recherche
		}
	}
	writeJSON(w, out)
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	v := s.view(r)
	if q == "" {
		writeJSON(w, map[string]any{"library": []TrackDTO{}, "catalog": []TrackDTO{}, "artists": []artistDTO{}})
		return
	}
	local, _ := s.st.Library(v.u.ID, q, 20, 0)
	have := map[string]bool{}
	for _, t := range local {
		have[t.Key] = true
	}
	// Les deux recherches du catalogue se font en parallèle.
	var artists []catalog.ArtistInfo
	done := make(chan struct{})
	go func() {
		artists, _ = s.Lib.DZ.SearchArtists(r.Context(), q, 6)
		close(done)
	}()
	remote := []TrackDTO{}
	if ms, err := s.Lib.DZ.Search(r.Context(), q, 25); err == nil {
		for _, m := range ms {
			if !have[match.Key(m.Artist, m.Title)] {
				remote = append(remote, v.meta(m, ""))
			}
		}
	}
	<-done
	writeJSON(w, map[string]any{"library": v.dtos(local), "catalog": remote, "artists": artistDTOs(artists)})
}

func (s *Server) chartList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Charts.List(r.Context()))
}

func (s *Server) chartTracks(w http.ResponseWriter, r *http.Request) {
	tracks, err := s.Charts.Tracks(r.Context(), r.URL.Query().Get("id"), 100)
	if err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, s.view(r).metas(tracks))
}

// chartSave copie un classement dans les playlists du compte ; les premiers titres sont mis en téléchargement.
func (s *Server) chartSave(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	tracks, err := s.Charts.Tracks(r.Context(), id, 100)
	if err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	pid, err := s.Lib.SavePlaylist(r.Context(), userOf(r).ID, "chart", s.Charts.Name(r.Context(), id), "Enregistré depuis les classements", tracks, 10)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]int64{"id": pid})
}

// ---- artistes et albums ----

func (s *Server) artist(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ctx, v := r.Context(), s.view(r)
	var (
		info    catalog.ArtistInfo
		infoErr error
		top     []model.Meta
		albums  []catalog.AlbumInfo
		related []catalog.ArtistInfo
		done    = make(chan struct{}, 4)
	)
	go func() { info, infoErr = s.Lib.DZ.Artist(ctx, id); done <- struct{}{} }()
	go func() { top, _ = s.Lib.DZ.ArtistTop(ctx, id, 50); done <- struct{}{} }()
	go func() { albums, _ = s.Lib.DZ.ArtistAlbums(ctx, id, 40); done <- struct{}{} }()
	go func() { related, _ = s.Lib.DZ.RelatedArtistsFull(ctx, id, 12); done <- struct{}{} }()
	for i := 0; i < 4; i++ {
		<-done
	}
	if infoErr != nil {
		fail(w, http.StatusNotFound, infoErr)
		return
	}
	writeJSON(w, map[string]any{
		"id": info.ID, "name": info.Name, "picture": info.Picture, "fans": info.Fans,
		"top": v.metas(top), "albums": albumDTOs(albums), "related": artistDTOs(related),
	})
}

type albumDTO struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Cover string `json:"cover,omitempty"`
	Year  int    `json:"year,omitempty"`
}

func albumDTOs(as []catalog.AlbumInfo) []albumDTO {
	out := make([]albumDTO, 0, len(as))
	for _, a := range as {
		out = append(out, albumDTO{a.ID, a.Title, a.Cover, a.Year})
	}
	return out
}

func (s *Server) album(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	info, tracks, err := s.Lib.DZ.Album(r.Context(), id)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, map[string]any{"id": info.ID, "title": info.Title, "cover": info.Cover, "year": info.Year,
		"artist": info.Artist, "artistId": info.ArtistID, "tracks": s.view(r).metas(tracks)})
}

// ---- morceaux ----

func (s *Server) liked(w http.ResponseWriter, r *http.Request) {
	v := s.view(r)
	ts, err := s.st.Liked(v.u.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, v.dtos(ts))
}

func (s *Server) track(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, s.view(r).dto(t))
}

// play : l'utilisateur lance un morceau. Il passe en tête de file, l'écoute est historisée,
// et les suites probables sont préparées pour qu'il n'y ait aucune attente ensuite.
func (s *Server) play(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	var body struct {
		Prev int64 `json:"prev"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	v := s.view(r)
	s.dl.Enqueue(t.ID, downloader.PrioNow)
	s.st.RecordPlay(v.u.ID, t.ID, body.Prev)
	go s.prefetchRecommendations(v.u.ID, t, 2)

	t, _ = s.st.Track(t.ID)
	writeJSON(w, v.dto(t))
}

// prefetch : demande de préparer un morceau (ex. le suivant de la file d'attente).
func (s *Server) prefetch(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	s.dl.Enqueue(t.ID, downloader.PrioNext)
	t, _ = s.st.Track(t.ID)
	writeJSON(w, s.view(r).dto(t))
}

func (s *Server) like(liked bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
		if err != nil {
			fail(w, http.StatusNotFound, err)
			return
		}
		v := s.view(r)
		if err := s.st.SetLike(v.u.ID, t.ID, liked); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		if liked { // un titre aimé doit être conservé : on le télécharge
			s.dl.Enqueue(t.ID, downloader.PrioPlaylist)
		}
		t, _ = s.st.Track(t.ID)
		d := v.dto(t)
		d.Liked = liked
		writeJSON(w, d)
	}
}

func (s *Server) retry(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	s.dl.Retry(t.ID)
	writeJSON(w, map[string]bool{"ok": true})
}

// setSource impose manuellement l'URL à télécharger (quand l'automatique s'est trompé ou a échoué).
func (s *Server) setSource(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || !strings.HasPrefix(body.URL, "http") {
		fail(w, http.StatusBadRequest, errors.New("url invalide"))
		return
	}
	s.st.SetSource(t.ID, "manual:"+body.URL, body.URL)
	s.dl.Enqueue(t.ID, downloader.PrioNow)
	writeJSON(w, map[string]bool{"ok": true})
}

// next : recommandations à enchaîner après ce morceau (lecture automatique).
func (s *Server) next(w http.ResponseWriter, r *http.Request) {
	t, err := s.Lib.Resolve(r.Context(), r.PathValue("ref"))
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n <= 0 || n > 20 {
		n = 5
	}
	v := s.view(r)
	cands, err := s.Reco.Next(r.Context(), v.u.ID, t, n)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	// le premier est préparé immédiatement, les autres en second
	list := v.cands(cands)
	for i, c := range cands {
		if lt, err := s.Lib.Ensure(r.Context(), c.Meta); err == nil && lt != nil {
			prio := downloader.PrioNext
			if i > 0 {
				prio = downloader.PrioPlaylist
			}
			s.dl.Enqueue(lt.ID, prio)
			list[i] = v.meta(c.Meta, c.Reason)
		}
	}
	writeJSON(w, list)
}

// stream sert le fichier audio avec support des Range (lecture, seek, Chromecast).
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	t, _ := s.st.Track(id)
	if t == nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(t.FilePath)
	if t.Status != model.StatusReady || err != nil {
		s.dl.Enqueue(id, downloader.PrioNow)
		w.Header().Set("Retry-After", "2")
		http.Error(w, "pas encore prêt: "+t.Status, http.StatusConflict)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	if strings.HasSuffix(t.FilePath, ".m4a") {
		w.Header().Set("Content-Type", "audio/mp4")
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	t, _ := s.st.Track(id)
	if t == nil {
		http.NotFound(w, r)
		return
	}
	// Pochette locale si le fichier est bien là ; sinon (supprimée, déplacée) on retombe sur l'URL d'origine.
	if t.CoverPath != "" {
		if _, err := os.Stat(t.CoverPath); err == nil {
			w.Header().Set("Cache-Control", "private, max-age=604800")
			http.ServeFile(w, r, t.CoverPath)
			return
		}
	}
	if t.CoverURL != "" {
		http.Redirect(w, r, t.CoverURL, http.StatusFound)
		return
	}
	http.NotFound(w, r)
}

// ---- playlists ----

type playlistDTO struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Description string     `json:"description,omitempty"`
	Count       int        `json:"count"`
	Cover       string     `json:"cover,omitempty"`
	Shared      bool       `json:"shared,omitempty"` // playlist commune à tous (classements automatiques)
	Editable    bool       `json:"editable"`
	Tracks      []TrackDTO `json:"tracks,omitempty"`
}

func canRead(p *store.Playlist, u *store.User) bool { return p.UserID == 0 || p.UserID == u.ID }
func canEdit(p *store.Playlist, u *store.User) bool {
	return p.UserID == u.ID || (p.UserID == 0 && u.IsAdmin())
}

func (s *Server) playlistDTO(p *store.Playlist, u *store.User) playlistDTO {
	return playlistDTO{ID: p.ID, Name: p.Name, Kind: p.Kind, Description: p.Description, Count: p.Count,
		Cover: s.st.PlaylistCover(p.ID), Shared: p.UserID == 0, Editable: canEdit(p, u)}
}

// playlistFor charge la playlist de l'URL et vérifie les droits du compte ; répond lui-même en cas d'erreur.
func (s *Server) playlistFor(w http.ResponseWriter, r *http.Request, edit bool) (*store.Playlist, []*model.Track, bool) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return nil, nil, false
	}
	p, tracks, err := s.st.Playlist(id)
	u := userOf(r)
	// Une playlist d'un autre compte est présentée comme inexistante (on ne révèle rien).
	if err != nil || !canRead(p, u) {
		http.NotFound(w, r)
		return nil, nil, false
	}
	if edit && !canEdit(p, u) {
		http.Error(w, "cette playlist n'est pas modifiable", http.StatusForbidden)
		return nil, nil, false
	}
	return p, tracks, true
}

func (s *Server) playlists(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	pls, err := s.st.Playlists(u.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]playlistDTO, 0, len(pls))
	for _, p := range pls {
		out = append(out, s.playlistDTO(p, u))
	}
	writeJSON(w, out)
}

func (s *Server) createPlaylist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || strings.TrimSpace(body.Name) == "" {
		fail(w, http.StatusBadRequest, errors.New("nom requis"))
		return
	}
	id, err := s.st.CreatePlaylist(userOf(r).ID, strings.TrimSpace(body.Name), "user", "")
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]int64{"id": id})
}

func (s *Server) playlist(w http.ResponseWriter, r *http.Request) {
	p, tracks, ok := s.playlistFor(w, r, false)
	if !ok {
		return
	}
	// ouvrir une playlist prépare ses premiers titres
	for i, t := range tracks {
		if i >= 3 {
			break
		}
		s.dl.Enqueue(t.ID, downloader.PrioPlaylist)
	}
	d := s.playlistDTO(p, userOf(r))
	d.Tracks = s.view(r).dtos(tracks)
	writeJSON(w, d)
}

func (s *Server) renamePlaylist(w http.ResponseWriter, r *http.Request) {
	p, _, ok := s.playlistFor(w, r, true)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || strings.TrimSpace(body.Name) == "" {
		fail(w, http.StatusBadRequest, errors.New("nom requis"))
		return
	}
	if err := s.st.RenamePlaylist(p.ID, strings.TrimSpace(body.Name)); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deletePlaylist(w http.ResponseWriter, r *http.Request) {
	p, _, ok := s.playlistFor(w, r, true)
	if !ok {
		return
	}
	if err := s.st.DeletePlaylist(p.ID); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addToPlaylist(w http.ResponseWriter, r *http.Request) {
	p, _, ok := s.playlistFor(w, r, true)
	if !ok {
		return
	}
	var body struct {
		Ref string `json:"ref"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, http.StatusBadRequest, errors.New("ref requis"))
		return
	}
	t, err := s.Lib.Resolve(r.Context(), body.Ref)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	if err := s.st.AddToPlaylist(p.ID, t.ID); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	s.dl.Enqueue(t.ID, downloader.PrioPlaylist) // ajouté à une playlist = on le veut en local
	writeJSON(w, s.view(r).dto(t))
}

func (s *Server) removeFromPlaylist(w http.ResponseWriter, r *http.Request) {
	p, _, ok := s.playlistFor(w, r, true)
	if !ok {
		return
	}
	tid, err := strconv.ParseInt(r.PathValue("ref"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := s.st.RemoveFromPlaylist(p.ID, tid); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sse pousse chaque changement d'état (en file, en cours, prêt, échec) à l'interface.
func (s *Server) sse(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		fail(w, http.StatusInternalServerError, errors.New("streaming non supporté"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ch, cancel := s.Hub.Subscribe()
	defer cancel()
	fmt.Fprint(w, ": ok\n\n")
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-ch:
			b, _ := json.Marshal(e)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
	}
}
