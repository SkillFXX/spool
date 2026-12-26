// Package autopilot maintient la bibliothèque "vivante" sans action de l'utilisateur :
// il rafraîchit les classements (Apple, Deezer) et télécharge à l'avance leurs meilleurs titres.
package autopilot

import (
	"context"
	"log/slog"
	"time"

	"spool/internal/catalog"
	"spool/internal/downloader"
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

// SyncCharts rafraîchit les classements et télécharge à l'avance leurs premiers titres (en tâche de fond),
// pour qu'ils soient prêts quand on les lance depuis l'accueil. Aucune playlist n'est créée : un classement
// n'entre dans la bibliothèque que si l'utilisateur l'y ajoute lui-même.
func (p *Pilot) SyncCharts(ctx context.Context) {
	for _, ch := range p.Charts.Defaults() {
		tracks, err := p.Charts.Tracks(ctx, ch.ID, 50)
		if err != nil {
			slog.Warn("chart indisponible", "chart", ch.Name, "err", err)
			continue
		}
		for i, m := range tracks {
			if i >= p.Prefetch {
				break
			}
			if t, err := p.Lib.Ensure(ctx, m); err == nil && t != nil {
				p.Lib.DL.Enqueue(t.ID, downloader.PrioBackground)
			}
		}
		slog.Info("chart préparé", "chart", ch.Name, "titres", len(tracks))
	}
}
