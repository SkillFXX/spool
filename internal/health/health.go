// Package health vérifie que tout ce dont Spool dépend répond (pour l'écran d'administration).
package health

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"spool/internal/lyrics"
	"strings"
	"sync"
	"time"

	"spool/internal/catalog"
	"spool/internal/config"
	"spool/internal/resolver"
	"spool/internal/store"
)

type Check struct {
	Name   string `json:"name"`
	Group  string `json:"group"`  // Système | Téléchargement | Catalogues
	Status string `json:"status"` // ok | warn | error | off
	Detail string `json:"detail"`
	Ms     int64  `json:"ms"`
}

type Checker struct {
	Cfg config.Config
	St  *store.Store
	Res *resolver.Resolver
	DZ  *catalog.Deezer
	LFM *catalog.LastFM // nil si non configuré
	Lyr *lyrics.Client
}

// Run lance toutes les vérifications en parallèle (chacune a sa limite de temps).
func (c *Checker) Run(ctx context.Context) []Check {
	type job struct {
		name, group string
		fn          func(context.Context) (status, detail string)
	}
	jobs := []job{
		{"Base de données", "Système", c.database},
		{"Dossier musique", "Système", c.musicDir},
		{"ffmpeg", "Système", c.ffmpeg},
		{"yt-dlp", "Téléchargement", c.ytdlp},
		{"Cookies YouTube", "Téléchargement", c.cookies},
		{"Recherche YouTube", "Téléchargement", c.youtube},
		{"Deezer (catalogue, similaires)", "Catalogues", c.deezer},
		{"Apple Music (classements)", "Catalogues", c.apple},
		{"LRCLIB (paroles)", "Catalogues", c.lrclib},
		{"Last.fm (recommandations)", "Catalogues", c.lastfm},
	}
	out := make([]Check, len(jobs))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			t0 := time.Now()
			st, detail := j.fn(cctx)
			out[i] = Check{j.name, j.group, st, detail, time.Since(t0).Milliseconds()}
		}()
	}
	wg.Wait()
	return out
}

func (c *Checker) database(context.Context) (string, string) {
	if err := c.St.Ping(); err != nil {
		return "error", err.Error()
	}
	tracks, ready, pls := c.St.Counts()
	return "ok", fmt.Sprintf("%d morceaux connus, %d téléchargés, %d playlists", tracks, ready, pls)
}

func (c *Checker) musicDir(context.Context) (string, string) {
	f, err := os.CreateTemp(c.Cfg.MusicDir, ".spool-check-*")
	if err != nil {
		return "error", "écriture impossible dans " + c.Cfg.MusicDir + " : " + err.Error()
	}
	f.Close()
	os.Remove(f.Name())
	abs, _ := filepath.Abs(c.Cfg.MusicDir)
	return "ok", abs
}

func (c *Checker) ffmpeg(ctx context.Context) (string, string) {
	out, err := exec.CommandContext(ctx, c.Cfg.FFmpeg, "-version").Output()
	if err != nil {
		return "error", "introuvable (" + c.Cfg.FFmpeg + ") : les titres ne seront ni étiquetés ni convertis"
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return "ok", strings.TrimSpace(line)
}

func (c *Checker) ytdlp(ctx context.Context) (string, string) {
	v, err := c.Res.Version(ctx)
	if err != nil {
		return "error", "introuvable ou en panne : aucun téléchargement possible (" + err.Error() + ")"
	}
	return "ok", "version " + v
}

func (c *Checker) cookies(context.Context) (string, string) {
	mode, detail := c.Res.CookiesMode()
	switch mode {
	case "file":
		if _, err := os.Stat(detail); err != nil {
			return "error", "fichier introuvable : " + detail
		}
		return "ok", "fichier cookies.txt : " + detail
	case "browser":
		return "ok", "cookies lus depuis le navigateur : " + detail
	}
	return "warn", "non configurés : YouTube peut bloquer les téléchargements (« confirmez que vous n'êtes pas un robot »)"
}

func (c *Checker) youtube(ctx context.Context) (string, string) {
	if err := c.Res.Probe(ctx); err != nil {
		return "error", err.Error()
	}
	return "ok", "recherche réussie"
}

func (c *Checker) deezer(ctx context.Context) (string, string) {
	if err := c.DZ.Ping(ctx); err != nil {
		return "error", err.Error()
	}
	return "ok", "API publique joignable"
}

func (c *Checker) apple(ctx context.Context) (string, string) {
	u := fmt.Sprintf("https://rss.marketingtools.apple.com/api/v2/%s/music/most-played/1/songs.json", strings.ToLower(c.Cfg.Country))
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "error", err.Error()
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return "error", fmt.Sprintf("HTTP %d pour le pays « %s »", resp.StatusCode, c.Cfg.Country)
	}
	return "ok", "flux RSS joignable (pays : " + c.Cfg.Country + ")"
}

func (c *Checker) lastfm(ctx context.Context) (string, string) {
	if c.LFM == nil {
		return "off", "non configuré (optionnel : LASTFM_API_KEY)"
	}
	if err := c.LFM.Ping(ctx); err != nil {
		return "error", err.Error()
	}
	return "ok", "clé API valide"
}

func (c *Checker) lrclib(ctx context.Context) (string, string) {
	if err := c.Lyr.Ping(ctx); err != nil {
		return "error", err.Error()
	}
	return "ok", "API publique joignable"
}
