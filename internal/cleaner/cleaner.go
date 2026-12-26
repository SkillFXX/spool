// Package cleaner libère de la place sur le disque : quand la musique téléchargée dépasse la taille choisie
// par l'administrateur, il supprime les fichiers les plus délaissés (écoutés il y a le plus longtemps, puis
// les moins écoutés). Un titre supprimé n'est pas perdu : il se retélécharge s'il est relancé.
package cleaner

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"strconv"
	"sync"
	"time"

	"spool/internal/store"
)

type Settings struct {
	Enabled       bool  `json:"enabled"`
	MaxBytes      int64 `json:"maxBytes"`
	KeepLiked     bool  `json:"keepLiked"`
	KeepPlaylists bool  `json:"keepPlaylists"`
}

type Report struct {
	Removed  int   `json:"removed"`
	Freed    int64 `json:"freed"`
	Before   int64 `json:"before"`
	After    int64 `json:"after"`
	Target   int64 `json:"target"`
	Possible int64 `json:"possible"` // ce qu'on peut libérer au total sans toucher aux titres protégés
	Dry      bool  `json:"dry"`
	At       int64 `json:"at"`
}

type Cleaner struct {
	st *store.Store

	mu   sync.Mutex // une seule passe à la fois
	last *Report
	kick chan struct{}
}

const (
	// On descend sous la limite (90 %) pour ne pas relancer un nettoyage à chaque nouveau téléchargement.
	targetRatio = 0.9
	// Un titre écouté ou ajouté depuis moins de 24 h n'est jamais supprimé.
	grace = 24 * time.Hour
	every = 10 * time.Minute
)

func New(st *store.Store) *Cleaner { return &Cleaner{st: st, kick: make(chan struct{}, 1)} }

func (c *Cleaner) Settings() Settings {
	n, _ := strconv.ParseInt(c.st.Setting("gc_max_bytes", "0"), 10, 64)
	return Settings{
		Enabled:       c.st.Setting("gc_enabled", "0") == "1",
		MaxBytes:      n,
		KeepLiked:     c.st.Setting("gc_keep_liked", "1") == "1",
		KeepPlaylists: c.st.Setting("gc_keep_playlists", "1") == "1",
	}
}

func (c *Cleaner) Save(s Settings) error {
	if s.MaxBytes < 0 {
		return errors.New("taille négative")
	}
	if s.Enabled && s.MaxBytes < 100<<20 {
		return errors.New("limite trop basse : 100 Mo minimum")
	}
	b := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	for k, v := range map[string]string{"gc_enabled": b(s.Enabled), "gc_max_bytes": strconv.FormatInt(s.MaxBytes, 10),
		"gc_keep_liked": b(s.KeepLiked), "gc_keep_playlists": b(s.KeepPlaylists)} {
		if err := c.st.SetSetting(k, v); err != nil {
			return err
		}
	}
	c.Kick() // le nouveau réglage s'applique tout de suite
	return nil
}

// Last renvoie le résultat de la dernière passe (nil si aucune depuis le démarrage).
func (c *Cleaner) Last() *Report {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

// Kick demande une passe sans attendre la prochaine échéance (ex : après un téléchargement).
func (c *Cleaner) Kick() {
	select {
	case c.kick <- struct{}{}:
	default:
	}
}

// Loop vérifie toutes les 10 minutes, et dès qu'on la sollicite.
func (c *Cleaner) Loop(ctx context.Context) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-c.kick:
			time.Sleep(2 * time.Second) // regroupe les demandes rapprochées
		}
		if s := c.Settings(); s.Enabled {
			if _, err := c.Run(false); err != nil {
				slog.Warn("nettoyage du disque", "err", err)
			}
		}
	}
}

type entry struct {
	path string
	size int64
	ids  []int64
}

// Run fait une passe. dry = true : calcule ce qui serait supprimé, sans rien toucher.
func (c *Cleaner) Run(dry bool) (Report, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.Settings()
	rep := Report{Dry: dry, At: time.Now().Unix(), Target: int64(float64(s.MaxBytes) * targetRatio)}

	// Taille réelle de la bibliothèque : un fichier partagé par plusieurs titres ne compte qu'une fois.
	all, err := c.st.ReadyTracks()
	if err != nil {
		return rep, err
	}
	sizes := map[string]int64{}
	for _, t := range all {
		if _, ok := sizes[t.FilePath]; ok || t.FilePath == "" {
			continue
		}
		if st, err := os.Stat(t.FilePath); err == nil {
			sizes[t.FilePath] = st.Size()
			rep.Before += st.Size()
		}
	}
	rep.After = rep.Before

	cands, err := c.st.EvictionCandidates(s.KeepLiked, s.KeepPlaylists, time.Now().Add(-grace).Unix())
	if err != nil {
		return rep, err
	}
	// Regroupe par fichier : on ne supprime un fichier que si tous les titres qui l'utilisent sont éligibles.
	byPath := map[string]*entry{}
	var order []*entry
	for _, t := range cands {
		sz, ok := sizes[t.FilePath]
		if !ok {
			continue // fichier déjà absent du disque
		}
		e := byPath[t.FilePath]
		if e == nil {
			e = &entry{path: t.FilePath, size: sz}
			byPath[t.FilePath] = e
			order = append(order, e)
		}
		e.ids = append(e.ids, t.ID)
	}
	users := map[string]int{}
	for _, t := range all {
		users[t.FilePath]++
	}
	var eligible []*entry
	for _, e := range order {
		if users[e.path] == len(e.ids) {
			eligible = append(eligible, e)
			rep.Possible += e.size
		}
	}

	if !s.Enabled && !dry {
		return rep, errors.New("nettoyage désactivé")
	}
	for _, e := range eligible {
		if rep.After <= rep.Target {
			break
		}
		if !dry {
			if err := os.Remove(e.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				slog.Warn("suppression impossible", "file", e.path, "err", err)
				continue
			}
			for _, id := range e.ids {
				if err := c.st.ClearFile(id); err != nil {
					return rep, err
				}
			}
		}
		rep.Removed += len(e.ids)
		rep.Freed += e.size
		rep.After -= e.size
	}
	if dry && s.MaxBytes == 0 {
		rep.Removed, rep.Freed, rep.After = 0, 0, rep.Before
	}
	if !dry {
		c.last = &rep
		if rep.Removed > 0 {
			slog.Info("nettoyage du disque", "supprimés", rep.Removed, "libéré_Mo", rep.Freed>>20, "reste_Mo", rep.After>>20)
		}
	}
	return rep, nil
}
