// Package lyrics récupère les paroles (synchronisées si possible) auprès de LRCLIB, une base ouverte et sans clé.
// https://lrclib.net/docs
package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"

	"spool/internal/match"
)

const base = "https://lrclib.net/api"

// LRCLIB demande de s'identifier ; on n'envoie rien de personnel.
const userAgent = "Spool/0.1 (https://github.com/SkillFXX/spool)"

type Line struct {
	T    float64 `json:"t"` // secondes
	Text string  `json:"text"`
}

// Result : ce que LRCLIB sait d'un titre.
type Result struct {
	Found        bool   `json:"found"`
	Instrumental bool   `json:"instrumental"`
	SyncedLRC    string `json:"-"` // texte brut [mm:ss.xx] ligne
	Plain        string `json:"plain,omitempty"`
}

type Client struct {
	hc  *http.Client
	lim *rate.Limiter
}

// 3 requêtes/s au plus : LRCLIB n'impose pas de limite stricte, mais c'est un service communautaire.
func New() *Client {
	return &Client{hc: &http.Client{Timeout: 10 * time.Second}, lim: rate.NewLimiter(rate.Limit(3), 3)}
}

type record struct {
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	Plain        string  `json:"plainLyrics"`
	Synced       string  `json:"syncedLyrics"`
}

var errNotFound = errors.New("introuvable")

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if err := c.lim.Wait(ctx); err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+path+"?"+q.Encode(), nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("lrclib: HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

// Find cherche les paroles d'un titre : correspondance exacte (artiste, titre, album, durée), puis avec le titre
// nettoyé (« feat. », « Remastered »…), puis une recherche libre dont on ne garde que le résultat de même durée.
func (c *Client) Find(ctx context.Context, artist, title, album string, duration int) (Result, error) {
	primary, clean := match.PrimaryArtist(artist), match.CleanTitle(title)
	attempts := []struct{ artist, title, album string }{{artist, title, album}}
	if primary != artist || clean != title {
		attempts = append(attempts, struct{ artist, title, album string }{primary, clean, album})
	}
	for _, a := range attempts {
		q := url.Values{"artist_name": {a.artist}, "track_name": {a.title}}
		if a.album != "" {
			q.Set("album_name", a.album)
		}
		if duration > 0 {
			q.Set("duration", strconv.Itoa(duration))
		}
		var rec record
		switch err := c.get(ctx, "/get", q, &rec); {
		case err == nil:
			return fromRecord(rec), nil
		case !errors.Is(err, errNotFound):
			return Result{}, err
		}
	}

	var recs []record
	if err := c.get(ctx, "/search", url.Values{"q": {primary + " " + clean}}, &recs); err != nil && !errors.Is(err, errNotFound) {
		return Result{}, err
	}
	if best, ok := pick(recs, primary, clean, duration); ok {
		return fromRecord(best), nil
	}
	return Result{}, nil
}

func fromRecord(r record) Result {
	return Result{Found: true, Instrumental: r.Instrumental, SyncedLRC: r.Synced, Plain: r.Plain}
}

// pick garde le meilleur résultat de recherche : même titre, même artiste, durée à ±4 s, de préférence synchronisé.
func pick(recs []record, artist, title string, duration int) (record, bool) {
	wantA, wantT := match.Normalize(artist), match.Normalize(title)
	var ok []record
	for _, r := range recs {
		if match.Normalize(match.CleanTitle(r.TrackName)) != wantT {
			continue
		}
		if a := match.Normalize(match.PrimaryArtist(r.ArtistName)); a != wantA && !strings.Contains(a, wantA) && !strings.Contains(wantA, a) {
			continue
		}
		if duration > 0 && r.Duration > 0 && math.Abs(r.Duration-float64(duration)) > 4 {
			continue
		}
		if r.Synced == "" && r.Plain == "" && !r.Instrumental {
			continue
		}
		ok = append(ok, r)
	}
	if len(ok) == 0 {
		return record{}, false
	}
	sort.SliceStable(ok, func(i, j int) bool {
		if (ok[i].Synced != "") != (ok[j].Synced != "") {
			return ok[i].Synced != ""
		}
		return math.Abs(ok[i].Duration-float64(duration)) < math.Abs(ok[j].Duration-float64(duration))
	})
	return ok[0], true
}

// Ping vérifie que LRCLIB répond (administration).
func (c *Client) Ping(ctx context.Context) error {
	var recs []record
	err := c.get(ctx, "/search", url.Values{"q": {"a"}}, &recs)
	if errors.Is(err, errNotFound) {
		return nil
	}
	return err
}

var stamp = regexp.MustCompile(`\[(\d+):(\d{1,2})(?:[.:](\d{1,3}))?\]`)

// ParseLRC transforme « [01:23.45] texte » en lignes horodatées, triées. Les balises de métadonnées
// ([ar:], [ti:]…) sont ignorées ; une ligne peut porter plusieurs horodatages (refrain répété).
func ParseLRC(lrc string) []Line {
	var out []Line
	for _, raw := range strings.Split(strings.ReplaceAll(lrc, "\r", ""), "\n") {
		ms := stamp.FindAllStringSubmatchIndex(raw, -1)
		if len(ms) == 0 {
			continue
		}
		text := strings.TrimSpace(stamp.ReplaceAllString(raw, ""))
		for _, m := range ms {
			min, _ := strconv.Atoi(raw[m[2]:m[3]])
			sec, _ := strconv.Atoi(raw[m[4]:m[5]])
			frac := 0.0
			if m[6] >= 0 {
				digits := raw[m[6]:m[7]]
				f, _ := strconv.Atoi(digits)
				frac = float64(f) / math.Pow10(len(digits))
			}
			out = append(out, Line{T: float64(min*60+sec) + frac, Text: text})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T < out[j].T })
	return out
}
