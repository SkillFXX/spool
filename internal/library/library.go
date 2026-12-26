// Package library relie catalogue, base de données et téléchargements :
// c'est la couche "métier" utilisée par l'API et par le pilote automatique.
package library

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"spool/internal/catalog"
	"spool/internal/downloader"
	"spool/internal/model"
	"spool/internal/store"
)

type Service struct {
	St *store.Store
	DZ *catalog.Deezer
	DL *downloader.Manager
}

// Ensure enregistre un morceau du catalogue en base (en le complétant : ISRC, année, BPM).
// S'il est déjà connu, aucun appel réseau n'est fait.
func (s *Service) Ensure(ctx context.Context, m model.Meta) (*model.Track, error) {
	if m.DZID != 0 {
		if t, err := s.St.ByDZ(m.DZID); err != nil || t != nil {
			return t, err
		}
	}
	return s.St.UpsertMeta(s.DZ.Enrich(ctx, m))
}

// Resolve accepte "42" (id local) ou "dz:3135556" (morceau du catalogue pas encore en base).
func (s *Service) Resolve(ctx context.Context, ref string) (*model.Track, error) {
	if dz, ok := strings.CutPrefix(ref, "dz:"); ok {
		id, err := strconv.ParseInt(dz, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("référence invalide: %s", ref)
		}
		if t, err := s.St.ByDZ(id); err != nil || t != nil {
			return t, err
		}
		m, err := s.DZ.Track(ctx, id)
		if err != nil {
			return nil, err
		}
		return s.St.UpsertMeta(m)
	}
	id, err := strconv.ParseInt(ref, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("référence invalide: %s", ref)
	}
	t, err := s.St.Track(id)
	if err == nil && t == nil {
		err = fmt.Errorf("morceau %d introuvable", id)
	}
	return t, err
}

// SavePlaylist crée ou met à jour une playlist automatique (chart, mix) du compte uid (0 = partagée) à partir d'une liste de morceaux
// et met en file les `prefetch` premiers (puis les suivants en tâche de fond).
func (s *Service) SavePlaylist(ctx context.Context, uid int64, kind, name, desc string, metas []model.Meta, prefetch int) (int64, error) {
	pl, err := s.St.PlaylistByName(uid, kind, name)
	if err != nil {
		return 0, err
	}
	var pid int64
	if pl != nil {
		pid = pl.ID
	} else if pid, err = s.St.CreatePlaylist(uid, name, kind, desc); err != nil {
		return 0, err
	}
	ids := make([]int64, 0, len(metas))
	for i, m := range metas {
		t, err := s.Ensure(ctx, m)
		if err != nil || t == nil {
			continue
		}
		ids = append(ids, t.ID)
		switch {
		case i < prefetch:
			s.DL.Enqueue(t.ID, downloader.PrioPlaylist)
		}
	}
	return pid, s.St.ReplacePlaylistTracks(pid, ids)
}
