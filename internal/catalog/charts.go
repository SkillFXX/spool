package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"spool/internal/model"
)

// ChartInfo décrit un classement disponible.
type ChartInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Charts agrège plusieurs sources de classements derrière une même interface.
// Identifiants : "dz-playlist:<id>", "dz-top", "apple:<pays>".
type Charts struct {
	dz      *Deezer
	country string
	hc      *http.Client

	mu     sync.Mutex
	cache  map[string]cached
	fails  map[string]time.Time // classements qui viennent d'échouer : on ne réessaie pas tout de suite
	list   []ChartInfo
	listAt time.Time
	sf     singleflight.Group // un seul chargement à la fois par classement
}

type cached struct {
	at     time.Time
	tracks []model.Meta
}

const (
	chartTTL     = 3 * time.Hour
	chartListTTL = time.Hour
	chartRetry   = 2 * time.Minute // pause avant de réessayer un classement en échec
)

func NewCharts(dz *Deezer, country string) *Charts {
	return &Charts{dz: dz, country: strings.ToLower(country), hc: &http.Client{Timeout: 15 * time.Second}, cache: map[string]cached{}, fails: map[string]time.Time{}}
}

// Playlists officielles Deezer "Top <pays>".
var deezerTop = map[string]int64{
	"fr": 1109890291, "us": 1313621735, "gb": 1111142221, "de": 1111143121, "es": 1116190041, "it": 1116187241,
}

const deezerTopWorld = 3155776842

// Defaults : classements suivis automatiquement (pays configuré + monde).
func (c *Charts) Defaults() []ChartInfo {
	var out []ChartInfo
	if id, ok := deezerTop[c.country]; ok { // Deezer en premier : une seule requête, affichage instantané
		out = append(out, ChartInfo{"dz-playlist:" + strconv.FormatInt(id, 10), "Deezer — Top " + strings.ToUpper(c.country), "Deezer"})
	}
	out = append(out,
		ChartInfo{"apple:" + c.country, "Apple Music — Top " + strings.ToUpper(c.country), "Apple"},
		ChartInfo{"dz-playlist:" + strconv.FormatInt(deezerTopWorld, 10), "Deezer — Top Monde", "Deezer"})
	return out
}

// List renvoie les classements par défaut puis les playlists tendance du moment.
func (c *Charts) List(ctx context.Context) []ChartInfo {
	c.mu.Lock()
	if c.list != nil && time.Since(c.listAt) < chartListTTL {
		l := c.list
		c.mu.Unlock()
		return l
	}
	c.mu.Unlock()
	out := c.Defaults()
	seen := map[string]bool{}
	for _, ch := range out {
		seen[ch.ID] = true
	}
	if pls, err := c.dz.ChartPlaylists(ctx, 12); err == nil {
		for _, p := range pls {
			id := "dz-playlist:" + strconv.FormatInt(p.ID, 10)
			if !seen[id] {
				out = append(out, ChartInfo{id, "Deezer — " + p.Title, "Deezer"})
			}
		}
		c.mu.Lock()
		c.list, c.listAt = out, time.Now() // en cas d'échec de Deezer, on ne met pas en cache la liste réduite
		c.mu.Unlock()
	}
	return out
}

// Name donne le nom d'un classement connu (pour nommer la playlist enregistrée).
func (c *Charts) Name(ctx context.Context, id string) string {
	for _, ch := range c.List(ctx) {
		if ch.ID == id {
			return ch.Name
		}
	}
	return id
}

func (c *Charts) Tracks(ctx context.Context, id string, n int) ([]model.Meta, error) {
	c.mu.Lock()
	if e, ok := c.cache[id]; ok && time.Since(e.at) < chartTTL && len(e.tracks) >= min(n, 1) {
		c.mu.Unlock()
		return cut(e.tracks, n), nil
	}
	if t, ok := c.fails[id]; ok && time.Since(t) < chartRetry {
		c.mu.Unlock()
		return nil, fmt.Errorf("classement momentanément indisponible")
	}
	c.mu.Unlock()

	v, err, _ := c.sf.Do(id, func() (any, error) { return c.load(ctx, id) })
	if err != nil {
		c.mu.Lock()
		c.fails[id] = time.Now()
		c.mu.Unlock()
		return nil, err
	}
	return cut(v.([]model.Meta), n), nil
}

// load va chercher un classement chez sa source (Deezer ou Apple) et le garde en mémoire.
func (c *Charts) load(ctx context.Context, id string) ([]model.Meta, error) {
	var tracks []model.Meta
	var err error
	kind, arg, _ := strings.Cut(id, ":")
	switch kind {
	case "dz-playlist":
		pid, perr := strconv.ParseInt(arg, 10, 64)
		if perr != nil {
			return nil, perr
		}
		tracks, err = c.dz.PlaylistTracks(ctx, pid, 100)
	case "dz-top":
		tracks, err = c.dz.ChartTracks(ctx, 100)
	case "apple":
		tracks, err = c.apple(ctx, arg)
	default:
		err = fmt.Errorf("classement inconnu : %s", id)
	}
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.cache[id] = cached{time.Now(), tracks}
	delete(c.fails, id)
	c.mu.Unlock()
	return tracks, nil
}

func cut(m []model.Meta, n int) []model.Meta {
	if n > 0 && len(m) > n {
		return m[:n]
	}
	return m
}

// apple lit le flux RSS public d'Apple Music, puis fait correspondre chaque titre à Deezer
// (pour obtenir une identité canonique : ISRC, album, cover HD).
func (c *Charts) apple(ctx context.Context, country string) ([]model.Meta, error) {
	u := fmt.Sprintf("https://rss.marketingtools.apple.com/api/v2/%s/music/most-played/50/songs.json", country)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("apple: HTTP %d", resp.StatusCode)
	}
	var feed struct {
		Feed struct {
			Results []struct {
				Name   string `json:"name"`
				Artist string `json:"artistName"`
			} `json:"results"`
		} `json:"feed"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, err
	}
	out := make([]model.Meta, len(feed.Feed.Results))
	found := make([]bool, len(feed.Feed.Results))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, r := range feed.Feed.Results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i], found[i] = c.dz.Find(ctx, r.Artist, r.Name)
		}()
	}
	wg.Wait()
	res := make([]model.Meta, 0, len(out))
	for i, m := range out {
		if found[i] {
			res = append(res, m)
		}
	}
	return res, nil
}
