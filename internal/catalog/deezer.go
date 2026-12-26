// Package catalog interroge les API publiques gratuites (Deezer, Apple RSS, Last.fm)
// pour connaître l'identité exacte des morceaux : titre, artiste, album, année, cover, ISRC, BPM.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"

	"spool/internal/match"
	"spool/internal/model"
)

// Deezer est un client de l'API publique (sans clé). Limite officielle : 50 requêtes / 5 s.
// Pour rester très en dessous : 8 requêtes/s au plus (rafale de 4 → 44 max sur 5 s), les réponses sont gardées
// 3 minutes, et deux appels identiques en même temps ne font qu'une requête.
type Deezer struct {
	hc   *http.Client
	lim  *rate.Limiter
	base string

	mu       sync.Mutex
	cache    map[string]dzCached
	cool     time.Time // quota dépassé : on ne parle plus à Deezer avant cette heure
	cooldown time.Duration
	sf       singleflight.Group
}

type dzCached struct {
	at   time.Time
	body []byte
}

const (
	dzCacheTTL        = 3 * time.Minute
	dzCacheMax        = 1000
	dzCooldownDefault = 5 * time.Second
)

var errQuota = fmt.Errorf("deezer: quota dépassé")

func NewDeezer() *Deezer {
	return &Deezer{
		hc:       &http.Client{Timeout: 15 * time.Second},
		lim:      rate.NewLimiter(rate.Limit(8), 4),
		base:     "https://api.deezer.com",
		cache:    map[string]dzCached{},
		cooldown: dzCooldownDefault,
	}
}

type dzArtist struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type dzTrack struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Duration    int      `json:"duration"`
	ISRC        string   `json:"isrc"`
	BPM         float64  `json:"bpm"`
	ReleaseDate string   `json:"release_date"`
	Artist      dzArtist `json:"artist"`
	Album       struct {
		Title    string `json:"title"`
		CoverXL  string `json:"cover_xl"`
		CoverBig string `json:"cover_big"`
	} `json:"album"`
}

func (t dzTrack) meta() model.Meta {
	year := 0
	if len(t.ReleaseDate) >= 4 {
		year, _ = strconv.Atoi(t.ReleaseDate[:4])
	}
	cover := t.Album.CoverXL
	if cover == "" {
		cover = t.Album.CoverBig
	}
	return model.Meta{DZID: t.ID, ISRC: t.ISRC, Title: t.Title, Artist: t.Artist.Name, ArtistDZID: t.Artist.ID,
		Album: t.Album.Title, Year: year, Duration: t.Duration, BPM: int(t.BPM), CoverURL: cover}
}

func metas(ts []dzTrack) []model.Meta {
	out := make([]model.Meta, 0, len(ts))
	for _, t := range ts {
		if t.ID != 0 && t.Title != "" {
			out = append(out, t.meta())
		}
	}
	return out
}

func (d *Deezer) get(ctx context.Context, path string, q url.Values, out any) error {
	u := d.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	body, err := d.fetch(ctx, u)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

// fetch renvoie le corps de la réponse : depuis la mémoire s'il est récent, sinon depuis Deezer.
func (d *Deezer) fetch(ctx context.Context, u string) ([]byte, error) {
	d.mu.Lock()
	if c, ok := d.cache[u]; ok && time.Since(c.at) < dzCacheTTL {
		d.mu.Unlock()
		return c.body, nil
	}
	d.mu.Unlock()

	// Appels identiques simultanés : une seule requête réelle, tout le monde reçoit la réponse.
	v, err, _ := d.sf.Do(u, func() (any, error) {
		body, err := d.request(ctx, u)
		if errors.Is(err, errQuota) { // un seul nouvel essai, après la pause
			body, err = d.request(ctx, u)
		}
		if err != nil {
			return nil, err
		}
		d.mu.Lock()
		if len(d.cache) >= dzCacheMax {
			for k, c := range d.cache { // purge les périmés ; si c'est encore plein, on repart de zéro
				if time.Since(c.at) >= dzCacheTTL {
					delete(d.cache, k)
				}
			}
			if len(d.cache) >= dzCacheMax {
				d.cache = map[string]dzCached{}
			}
		}
		d.cache[u] = dzCached{time.Now(), body}
		d.mu.Unlock()
		return body, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

// request fait une vraie requête, en respectant la cadence et la pause après un dépassement de quota.
func (d *Deezer) request(ctx context.Context, u string) ([]byte, error) {
	d.mu.Lock()
	wait := time.Until(d.cool)
	d.mu.Unlock()
	if wait > 0 {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err := d.lim.Wait(ctx); err != nil {
		return nil, err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := d.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		d.pause()
		return nil, errQuota
	}
	// Deezer répond parfois 200 avec {"error": {...}} ; le code 4 est « quota dépassé ».
	var e struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error != nil {
		if e.Error.Code == 4 {
			d.pause()
			return nil, errQuota
		}
		return nil, fmt.Errorf("deezer: %s", e.Error.Message)
	}
	return body, nil
}

func (d *Deezer) pause() {
	d.mu.Lock()
	d.cool = time.Now().Add(d.cooldown)
	d.mu.Unlock()
}

type trackList struct {
	Data []dzTrack `json:"data"`
}

func limitQ(n int) url.Values { return url.Values{"limit": {strconv.Itoa(n)}} }

// Search cherche des morceaux par texte libre.
func (d *Deezer) Search(ctx context.Context, q string, n int) ([]model.Meta, error) {
	v := limitQ(n)
	v.Set("q", q)
	var r trackList
	if err := d.get(ctx, "/search/track", v, &r); err != nil {
		return nil, err
	}
	return metas(r.Data), nil
}

// Track renvoie la fiche complète (ISRC, BPM, date de sortie), absente des listes.
func (d *Deezer) Track(ctx context.Context, id int64) (model.Meta, error) {
	var t dzTrack
	if err := d.get(ctx, "/track/"+strconv.FormatInt(id, 10), nil, &t); err != nil {
		return model.Meta{}, err
	}
	if t.ID == 0 {
		return model.Meta{}, fmt.Errorf("deezer: morceau %d introuvable", id)
	}
	return t.meta(), nil
}

// Enrich complète un Meta issu d'une liste avec la fiche complète.
func (d *Deezer) Enrich(ctx context.Context, m model.Meta) model.Meta {
	if m.DZID == 0 || (m.ISRC != "" && m.Year != 0) {
		return m
	}
	full, err := d.Track(ctx, m.DZID)
	if err != nil {
		return m
	}
	return full
}

// Find retrouve le morceau exact d'après "artiste + titre" (utile pour Apple, Last.fm...).
func (d *Deezer) Find(ctx context.Context, artist, title string) (model.Meta, bool) {
	queries := []string{fmt.Sprintf(`artist:"%s" track:"%s"`, artist, title), artist + " " + title}
	want := match.Key(artist, title)
	for _, q := range queries {
		res, err := d.Search(ctx, q, 5)
		if err != nil {
			continue
		}
		for _, m := range res {
			if match.Key(m.Artist, m.Title) == want {
				return m, true
			}
		}
	}
	return model.Meta{}, false
}

type Artist struct {
	ID   int64
	Name string
}

func (d *Deezer) ArtistTop(ctx context.Context, id int64, n int) ([]model.Meta, error) {
	var r trackList
	err := d.get(ctx, fmt.Sprintf("/artist/%d/top", id), limitQ(n), &r)
	return metas(r.Data), err
}

// ArtistRadio : mix de titres d'artistes proches, calculé par Deezer.
func (d *Deezer) ArtistRadio(ctx context.Context, id int64, n int) ([]model.Meta, error) {
	var r trackList
	err := d.get(ctx, fmt.Sprintf("/artist/%d/radio", id), limitQ(n), &r)
	return metas(r.Data), err
}

func (d *Deezer) RelatedArtists(ctx context.Context, id int64, n int) ([]Artist, error) {
	var r struct {
		Data []dzArtist `json:"data"`
	}
	if err := d.get(ctx, fmt.Sprintf("/artist/%d/related", id), limitQ(n), &r); err != nil {
		return nil, err
	}
	out := make([]Artist, 0, len(r.Data))
	for _, a := range r.Data {
		out = append(out, Artist{a.ID, a.Name})
	}
	return out, nil
}

// PlaylistTracks lit une playlist publique (les charts par pays sont des playlists Deezer).
func (d *Deezer) PlaylistTracks(ctx context.Context, id int64, n int) ([]model.Meta, error) {
	var r trackList
	err := d.get(ctx, fmt.Sprintf("/playlist/%d/tracks", id), limitQ(n), &r)
	return metas(r.Data), err
}

type PlaylistInfo struct {
	ID    int64
	Title string
	Cover string
}

// ChartPlaylists : playlists tendance du moment.
func (d *Deezer) ChartPlaylists(ctx context.Context, n int) ([]PlaylistInfo, error) {
	var r struct {
		Data []struct {
			ID      int64  `json:"id"`
			Title   string `json:"title"`
			Picture string `json:"picture_big"`
		} `json:"data"`
	}
	if err := d.get(ctx, "/chart/0/playlists", limitQ(n), &r); err != nil {
		return nil, err
	}
	out := make([]PlaylistInfo, 0, len(r.Data))
	for _, p := range r.Data {
		out = append(out, PlaylistInfo{p.ID, strings.TrimSpace(p.Title), p.Picture})
	}
	return out, nil
}

// ChartTracks : top mondial (genre 0).
func (d *Deezer) ChartTracks(ctx context.Context, n int) ([]model.Meta, error) {
	var r trackList
	err := d.get(ctx, "/chart/0/tracks", limitQ(n), &r)
	return metas(r.Data), err
}

// ---- artistes et albums ----

type ArtistInfo struct {
	ID      int64
	Name    string
	Picture string
	Fans    int
}

type AlbumInfo struct {
	ID       int64
	Title    string
	Cover    string
	Year     int
	Artist   string
	ArtistID int64
}

func yearOf(date string) int {
	if len(date) >= 4 {
		y, _ := strconv.Atoi(date[:4])
		return y
	}
	return 0
}

func (d *Deezer) Ping(ctx context.Context) error {
	var r trackList
	return d.get(ctx, "/chart/0/tracks", limitQ(1), &r)
}

func (d *Deezer) Artist(ctx context.Context, id int64) (ArtistInfo, error) {
	var a struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		XL    string `json:"picture_xl"`
		Big   string `json:"picture_big"`
		NbFan int    `json:"nb_fan"`
	}
	if err := d.get(ctx, fmt.Sprintf("/artist/%d", id), nil, &a); err != nil {
		return ArtistInfo{}, err
	}
	if a.ID == 0 {
		return ArtistInfo{}, fmt.Errorf("artiste %d introuvable", id)
	}
	pic := a.XL
	if pic == "" {
		pic = a.Big
	}
	return ArtistInfo{a.ID, a.Name, pic, a.NbFan}, nil
}

type albumJSON struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	CoverXL     string   `json:"cover_xl"`
	CoverBig    string   `json:"cover_big"`
	ReleaseDate string   `json:"release_date"`
	Artist      dzArtist `json:"artist"`
}

func (a albumJSON) info() AlbumInfo {
	cover := a.CoverXL
	if cover == "" {
		cover = a.CoverBig
	}
	return AlbumInfo{a.ID, a.Title, cover, yearOf(a.ReleaseDate), a.Artist.Name, a.Artist.ID}
}

func (d *Deezer) ArtistAlbums(ctx context.Context, id int64, n int) ([]AlbumInfo, error) {
	var r struct {
		Data []albumJSON `json:"data"`
	}
	if err := d.get(ctx, fmt.Sprintf("/artist/%d/albums", id), limitQ(n), &r); err != nil {
		return nil, err
	}
	out := make([]AlbumInfo, 0, len(r.Data))
	for _, a := range r.Data {
		out = append(out, a.info())
	}
	return out, nil
}

// RelatedArtistsFull : artistes similaires avec leur photo.
func (d *Deezer) RelatedArtistsFull(ctx context.Context, id int64, n int) ([]ArtistInfo, error) {
	var r struct {
		Data []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
			Pic  string `json:"picture_big"`
		} `json:"data"`
	}
	if err := d.get(ctx, fmt.Sprintf("/artist/%d/related", id), limitQ(n), &r); err != nil {
		return nil, err
	}
	out := make([]ArtistInfo, 0, len(r.Data))
	for _, a := range r.Data {
		out = append(out, ArtistInfo{ID: a.ID, Name: a.Name, Picture: a.Pic})
	}
	return out, nil
}

// SearchArtists cherche des artistes par nom.
func (d *Deezer) SearchArtists(ctx context.Context, q string, n int) ([]ArtistInfo, error) {
	v := limitQ(n)
	v.Set("q", q)
	var r struct {
		Data []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
			Pic  string `json:"picture_big"`
			Fans int    `json:"nb_fan"`
		} `json:"data"`
	}
	if err := d.get(ctx, "/search/artist", v, &r); err != nil {
		return nil, err
	}
	out := make([]ArtistInfo, 0, len(r.Data))
	for _, a := range r.Data {
		out = append(out, ArtistInfo{a.ID, a.Name, a.Pic, a.Fans})
	}
	return out, nil
}

// Album renvoie l'album et ses morceaux (avec l'album, l'année et la pochette renseignés).
func (d *Deezer) Album(ctx context.Context, id int64) (AlbumInfo, []model.Meta, error) {
	var a albumJSON
	if err := d.get(ctx, fmt.Sprintf("/album/%d", id), nil, &a); err != nil {
		return AlbumInfo{}, nil, err
	}
	if a.ID == 0 {
		return AlbumInfo{}, nil, fmt.Errorf("album %d introuvable", id)
	}
	var r trackList
	if err := d.get(ctx, fmt.Sprintf("/album/%d/tracks", id), limitQ(100), &r); err != nil {
		return AlbumInfo{}, nil, err
	}
	info := a.info()
	out := make([]model.Meta, 0, len(r.Data))
	for _, t := range r.Data {
		m := t.meta()
		m.Album, m.CoverURL, m.Year = info.Title, info.Cover, info.Year
		if m.Artist == "" {
			m.Artist, m.ArtistDZID = info.Artist, info.ArtistID
		}
		out = append(out, m)
	}
	return info, out, nil
}
