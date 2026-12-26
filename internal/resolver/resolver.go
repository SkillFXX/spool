// Package resolver trouve la bonne source audio d'un morceau (via yt-dlp) et la télécharge.
package resolver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/time/rate"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"spool/internal/match"
)

var ErrNoMatch = errors.New("aucune source fiable trouvée")

type Resolver struct {
	bin   string
	extra []string // options communes à tous les appels (cookies)
	// Cadence vers YouTube : une commande réseau toutes les 0,8 s au plus (rafale de 3). Évite de ressembler
	// à un robot (blocage « confirmez que vous n'êtes pas un robot ») quand beaucoup de titres s'enchaînent.
	lim *rate.Limiter
}

// New : cookiesFrom ("firefox", "chrome"...) ou cookiesFile permettent de passer l'anti-bot de YouTube.
func New(ytdlp, cookiesFrom, cookiesFile string) *Resolver {
	r := &Resolver{bin: ytdlp, lim: rate.NewLimiter(rate.Every(800*time.Millisecond), 3)}
	if cookiesFile != "" {
		r.extra = []string{"--cookies", cookiesFile}
	} else if cookiesFrom != "" {
		r.extra = []string{"--cookies-from-browser", cookiesFrom}
	}
	return r
}

// Available vérifie que yt-dlp est installé.
func (r *Resolver) Available() error {
	_, err := exec.LookPath(r.bin)
	return err
}

type Result struct {
	Candidate match.Candidate
	Score     float64
	Why       []string
}

// Les requêtes sont essayées dans l'ordre ; on s'arrête dès qu'un résultat est excellent.
// 1) YouTube : "Artiste - Titre" fait remonter les chaînes "Topic" (audio officiel)
// 2) YouTube : « provided to youtube » (Topic), puis variante explicitement "audio"
// 3) SoundCloud en dernier recours
func queries(w match.Want) []struct{ prefix, text string } {
	base := w.Artist + " - " + w.Title
	return []struct{ prefix, text string }{
		{"ytsearch8", base},
		{"ytsearch8", base + " provided to youtube"}, // fait remonter les chaînes « Topic » générées par YouTube
		{"ytsearch8", base + " official audio"},
		{"scsearch5", w.Artist + " " + w.Title},
	}
}

// Find cherche et note les résultats ; échoue plutôt que de renvoyer une mauvaise version.
func (r *Resolver) Find(ctx context.Context, w match.Want) (Result, error) {
	var best Result
	best.Score = -1000
	var lastErr error
	for _, q := range queries(w) {
		cands, err := r.search(ctx, q.prefix, q.text)
		if err != nil {
			lastErr = err
			continue
		}
		for _, c := range cands {
			s, why := match.Score(w, c)
			if s > best.Score {
				best = Result{c, s, why}
			}
		}
		if best.Score >= match.GoodScore {
			break
		}
	}
	if best.Score < match.MinScore {
		if lastErr != nil && best.Score == -1000 {
			return best, lastErr
		}
		return best, fmt.Errorf("%w (meilleur score %.0f)", ErrNoMatch, best.Score)
	}
	return best, nil
}

func (r *Resolver) search(ctx context.Context, prefix, text string) ([]match.Candidate, error) {
	if err := r.lim.Wait(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := r.run(ctx, "--flat-playlist", "-J", "--no-warnings", "--ignore-errors", prefix+":"+text)
	if err != nil {
		return nil, err
	}
	var res struct {
		Entries []struct {
			ID         string  `json:"id"`
			Title      string  `json:"title"`
			URL        string  `json:"url"`
			WebpageURL string  `json:"webpage_url"`
			Channel    string  `json:"channel"`
			Uploader   string  `json:"uploader"`
			Duration   float64 `json:"duration"`
			Verified   bool    `json:"channel_is_verified"`
			Views      int64   `json:"view_count"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, fmt.Errorf("réponse yt-dlp illisible: %w", err)
	}
	source := "youtube"
	if strings.HasPrefix(prefix, "sc") {
		source = "soundcloud"
	}
	var cands []match.Candidate
	for _, e := range res.Entries {
		u := e.WebpageURL
		if u == "" {
			u = e.URL
		}
		ch := e.Channel
		if ch == "" {
			ch = e.Uploader
		}
		if e.ID == "" || u == "" {
			continue
		}
		cands = append(cands, match.Candidate{ID: source + ":" + e.ID, Title: e.Title, Channel: ch, URL: u, Duration: e.Duration, Source: source, Verified: e.Verified, Views: e.Views})
	}
	return cands, nil
}

// Download récupère l'audio en m4a (AAC, lisible partout, y compris Chromecast).
// outBase est le chemin sans extension ; le chemin final est renvoyé.
func (r *Resolver) Download(ctx context.Context, url, outBase string) (string, error) {
	if err := r.lim.Wait(ctx); err != nil {
		return "", err
	}
	out, err := r.run(ctx,
		"-f", "bestaudio[ext=m4a]/bestaudio/best",
		"-x", "--audio-format", "m4a",
		"--no-playlist", "--no-warnings", "--no-mtime",
		"--socket-timeout", "20", "--retries", "3",
		"-o", outBase+".%(ext)s",
		"--print", "after_move:filepath",
		"--", url)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	path := strings.TrimSpace(lines[len(lines)-1])
	if path == "" {
		matches, _ := filepath.Glob(outBase + ".*")
		if len(matches) == 0 {
			return "", errors.New("yt-dlp n'a produit aucun fichier")
		}
		path = matches[0]
	}
	return path, nil
}

func (r *Resolver) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, r.bin, append(append([]string{}, r.extra...), args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "ERROR:"); i >= 0 {
			msg = msg[i:]
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return nil, fmt.Errorf("yt-dlp: %v: %s", err, msg)
	}
	return stdout.Bytes(), nil
}

// Version renvoie la version de yt-dlp installée.
func (r *Resolver) Version(ctx context.Context) (string, error) {
	out, err := r.run(ctx, "--version")
	return strings.TrimSpace(string(out)), err
}

// Probe fait une vraie recherche YouTube : elle échoue si YouTube bloque (anti-bot, réseau...).
func (r *Resolver) Probe(ctx context.Context) error {
	_, err := r.search(ctx, "ytsearch1", "test")
	return err
}

// CookiesMode décrit comment YouTube est authentifié, sans révéler de secret.
func (r *Resolver) CookiesMode() (mode, detail string) {
	if len(r.extra) == 2 {
		if r.extra[0] == "--cookies" {
			return "file", r.extra[1]
		}
		return "browser", r.extra[1]
	}
	return "", ""
}
