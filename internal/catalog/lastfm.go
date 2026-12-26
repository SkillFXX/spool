package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

// LastFM est optionnel : actif seulement si une clé API (gratuite) est configurée.
type LastFM struct {
	key string
	hc  *http.Client
	lim *rate.Limiter // les conditions de Last.fm : environ 5 requêtes/s au maximum
}

func NewLastFM(key string) *LastFM {
	if key == "" {
		return nil
	}
	return &LastFM{key: key, hc: &http.Client{Timeout: 10 * time.Second}, lim: rate.NewLimiter(rate.Limit(3), 2)}
}

type NameTitle struct{ Artist, Title string }

// SimilarTracks : titres que les auditeurs de Last.fm écoutent avec celui-ci.
func (l *LastFM) SimilarTracks(ctx context.Context, artist, title string, n int) ([]NameTitle, error) {
	q := url.Values{"method": {"track.getsimilar"}, "artist": {artist}, "track": {title},
		"limit": {strconv.Itoa(n)}, "autocorrect": {"1"}, "api_key": {l.key}, "format": {"json"}}
	if err := l.lim.Wait(ctx); err != nil {
		return nil, err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://ws.audioscrobbler.com/2.0/?"+q.Encode(), nil)
	resp, err := l.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var r struct {
		Similar struct {
			Track []struct {
				Name   string `json:"name"`
				Artist struct {
					Name string `json:"name"`
				} `json:"artist"`
			} `json:"track"`
		} `json:"similartracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	out := make([]NameTitle, 0, len(r.Similar.Track))
	for _, t := range r.Similar.Track {
		out = append(out, NameTitle{t.Artist.Name, t.Name})
	}
	return out, nil
}

// Ping vérifie que la clé API est acceptée.
func (l *LastFM) Ping(ctx context.Context) error {
	q := url.Values{"method": {"chart.gettoptracks"}, "limit": {"1"}, "api_key": {l.key}, "format": {"json"}}
	if err := l.lim.Wait(ctx); err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://ws.audioscrobbler.com/2.0/?"+q.Encode(), nil)
	resp, err := l.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var r struct {
		Error   int    `json:"error"`
		Message string `json:"message"`
	}
	json.NewDecoder(resp.Body).Decode(&r)
	if r.Error != 0 {
		return fmt.Errorf("%s", r.Message)
	}
	return nil
}
