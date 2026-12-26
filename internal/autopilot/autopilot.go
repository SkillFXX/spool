// Package autopilot maintient la bibliothèque "vivante" sans action de l'utilisateur :
// il rafraîchit les classements (Apple, Deezer) en playlists et télécharge les meilleurs titres.
package autopilot

import (
	"context"
	"log/slog"
	"time"

	"spool/internal/catalog"
	"spool/internal/library"
)

type Pilot struct {
	Lib      *library.Service
	Charts   *catalog.Charts
	Prefetch int // nombre de titres téléchargés par classement
}

// Run synchronise au démarrage puis toutes les 6 h.
func (p *Pilot) Run(ctx context.Context) {
	select {
	case <-time.After(15 * time.Second): // laisse le serveur démarrer tranquillement
	case <-ctx.Done():
		return
	}
	for {
		p.SyncCharts(ctx)
		select {
		case <-time.After(6 * time.Hour):
		case <-ctx.Done():
			return
		}
	}
}

func (p *Pilot) SyncCharts(ctx context.Context) {
	for _, ch := range p.Charts.Defaults() {
		tracks, err := p.Charts.Tracks(ctx, ch.ID, 50)
		if err != nil {
			slog.Warn("chart indisponible", "chart", ch.Name, "err", err)
			continue
		}
		if _, err := p.Lib.SavePlaylist(ctx, 0, "chart", ch.Name, "Mis à jour automatiquement", tracks, p.Prefetch); err != nil {
			slog.Warn("chart non enregistré", "chart", ch.Name, "err", err)
			continue
		}
		slog.Info("chart synchronisé", "chart", ch.Name, "titres", len(tracks))
	}
}
