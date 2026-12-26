// Spool : plateforme de streaming musical auto-hébergée qui télécharge ce que tu écoutes.
package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"spool/internal/cleaner"
	"spool/internal/lyrics"
	"syscall"
	"time"

	"spool/internal/autopilot"
	"spool/internal/catalog"
	"spool/internal/config"
	"spool/internal/downloader"
	"spool/internal/events"
	"spool/internal/health"
	"spool/internal/library"
	"spool/internal/reco"
	"spool/internal/resolver"
	"spool/internal/server"
	"spool/internal/store"
)

//go:embed all:web/dist
var webFS embed.FS

func main() {
	cfg := config.Load()
	if err := run(cfg); err != nil {
		slog.Error("arrêt", "err", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	for _, d := range []string{cfg.DataDir, cfg.MusicDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	st, err := store.Open(filepath.Join(cfg.DataDir, "spool.db"))
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res := resolver.New(cfg.YtDlp, cfg.CookiesFrom, cfg.CookiesFile)
	if err := res.Available(); err != nil {
		slog.Warn("yt-dlp introuvable : la lecture de la bibliothèque marche, mais rien ne sera téléchargé", "bin", cfg.YtDlp)
	}

	hub := events.New()
	dz := catalog.NewDeezer()
	charts := catalog.NewCharts(dz, cfg.Country)
	dl := downloader.New(cfg, st, res, hub)
	lib := &library.Service{St: st, DZ: dz, DL: dl}
	lfm := catalog.NewLastFM(cfg.LastFMKey)
	eng := reco.New(st, dz, lfm)
	lyr := lyrics.New()
	checker := &health.Checker{Cfg: cfg, St: st, Res: res, DZ: dz, LFM: lfm, Lyr: lyr}

	st.RemoveSharedCharts()
	dl.Start(ctx)
	gc := cleaner.New(st)
	go gc.Loop(ctx)
	if cfg.AutoCharts > 0 {
		go (&autopilot.Pilot{Lib: lib, Charts: charts, Prefetch: cfg.AutoCharts}).Run(ctx)
	}

	web, _ := fs.Sub(webFS, "web/dist")
	srv := &http.Server{Addr: cfg.Addr, Handler: server.New(server.Deps{Lib: lib, Reco: eng, Charts: charts, Hub: hub, Health: checker, Cleaner: gc, Lyrics: lyr, Cfg: cfg, Web: web})}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	if n, _ := st.UserCount(); n == 0 {
		slog.Info("Aucun compte : ouvre l'interface pour créer le compte administrateur")
	}
	slog.Info("Spool démarré", "addr", cfg.Addr, "musique", cfg.MusicDir)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
