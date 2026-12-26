// Package downloader gère la file de téléchargement priorisée.
//
// Priorités (plus petit = plus urgent) :
//
//	PrioNow      0  l'utilisateur vient d'appuyer sur lecture
//	PrioNext     1  le morceau qui sera joué ensuite (file d'attente / recommandation)
//	PrioPlaylist 2  contenu d'une playlist ouverte ou enregistrée
//	PrioBackground 3  charts automatiques, mix quotidiens
package downloader

import (
	"container/heap"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"spool/internal/config"
	"spool/internal/events"
	"spool/internal/match"
	"spool/internal/model"
	"spool/internal/resolver"
	"spool/internal/store"
)

const (
	PrioNow        = 0
	PrioNext       = 1
	PrioPlaylist   = 2
	PrioBackground = 3
)

type job struct {
	id    int64
	prio  int
	seq   int64
	index int
}

type jobHeap []*job

func (h jobHeap) Len() int { return len(h) }
func (h jobHeap) Less(i, j int) bool {
	if h[i].prio != h[j].prio {
		return h[i].prio < h[j].prio
	}
	return h[i].seq < h[j].seq
}
func (h jobHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index, h[j].index = i, j
}
func (h *jobHeap) Push(x any) { j := x.(*job); j.index = len(*h); *h = append(*h, j) }
func (h *jobHeap) Pop() any {
	old := *h
	n := len(old)
	j := old[n-1]
	*h = old[:n-1]
	return j
}

type Manager struct {
	cfg config.Config
	st  *store.Store
	res *resolver.Resolver
	hub *events.Hub
	log *slog.Logger

	mu      sync.Mutex
	cond    *sync.Cond
	queue   jobHeap
	pending map[int64]*job // en attente dans la file
	running map[int64]bool // en cours de traitement
	seq     int64
}

func New(cfg config.Config, st *store.Store, res *resolver.Resolver, hub *events.Hub) *Manager {
	m := &Manager{cfg: cfg, st: st, res: res, hub: hub, log: slog.Default(),
		pending: map[int64]*job{}, running: map[int64]bool{}}
	m.cond = sync.NewCond(&m.mu)
	return m
}

// Start relance les téléchargements interrompus puis démarre les workers.
func (m *Manager) Start(ctx context.Context) {
	if err := os.MkdirAll(m.tmpDir(), 0o755); err == nil {
		// les fichiers temporaires d'un arrêt brutal ne servent plus à rien
		old, _ := filepath.Glob(filepath.Join(m.tmpDir(), "*"))
		for _, f := range old {
			os.Remove(f)
		}
	}
	os.MkdirAll(m.coverDir(), 0o755)
	if interrupted, err := m.st.Interrupted(); err == nil {
		for _, t := range interrupted {
			m.Enqueue(t.ID, PrioPlaylist)
		}
	}
	for i := 0; i < max(1, m.cfg.Workers); i++ {
		go m.worker(ctx)
	}
	go func() { <-ctx.Done(); m.cond.Broadcast() }()
}

func (m *Manager) tmpDir() string   { return filepath.Join(m.cfg.DataDir, "tmp") }
func (m *Manager) coverDir() string { return filepath.Join(m.cfg.DataDir, "covers") }

// Enqueue met un morceau en file (ou remonte sa priorité s'il y est déjà). Sans effet s'il est prêt.
func (m *Manager) Enqueue(id int64, prio int) {
	t, err := m.st.Track(id)
	if err != nil || t == nil {
		return
	}
	if t.Status == model.StatusReady && fileExists(t.FilePath) {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running[id] {
		return
	}
	if j, ok := m.pending[id]; ok {
		if prio < j.prio {
			j.prio = prio
			heap.Fix(&m.queue, j.index)
		}
		return
	}
	m.seq++
	j := &job{id: id, prio: prio, seq: m.seq}
	m.pending[id] = j
	heap.Push(&m.queue, j)
	m.st.SetStatus(id, model.StatusQueued)
	m.hub.Publish(events.Event{Track: id, Status: model.StatusQueued})
	m.cond.Signal()
}

// Retry relance un morceau en échec avec une résolution de source propre.
func (m *Manager) Retry(id int64) {
	m.st.ResetSource(id)
	m.Enqueue(id, PrioNow)
}

func (m *Manager) worker(ctx context.Context) {
	for {
		m.mu.Lock()
		for m.queue.Len() == 0 && ctx.Err() == nil {
			m.cond.Wait()
		}
		if ctx.Err() != nil {
			m.mu.Unlock()
			return
		}
		j := heap.Pop(&m.queue).(*job)
		delete(m.pending, j.id)
		m.running[j.id] = true
		m.mu.Unlock()

		m.process(ctx, j.id)

		m.mu.Lock()
		delete(m.running, j.id)
		m.mu.Unlock()
	}
}

func (m *Manager) process(ctx context.Context, id int64) {
	t, err := m.st.Track(id)
	if err != nil || t == nil {
		return
	}
	m.st.SetStatus(id, model.StatusDownloading)
	m.hub.Publish(events.Event{Track: id, Status: model.StatusDownloading})

	if err := m.fetch(ctx, t); err != nil {
		if ctx.Err() != nil {
			m.st.SetStatus(id, model.StatusQueued) // arrêt propre : reprendra au prochain démarrage
			return
		}
		m.log.Warn("téléchargement échoué", "track", t.Artist+" - "+t.Title, "err", err)
		m.st.SetFailed(id, err.Error())
		m.hub.Publish(events.Event{Track: id, Status: model.StatusFailed, Error: err.Error()})
		return
	}
	m.log.Info("prêt", "track", t.Artist+" - "+t.Title)
	m.hub.Publish(events.Event{Track: id, Status: model.StatusReady})
}

func (m *Manager) fetch(ctx context.Context, t *model.Track) error {
	// 1. Trouver la source (sauf si déjà choisie, par un essai précédent ou manuellement)
	if t.SourceURL == "" {
		r, err := m.res.Find(ctx, match.Want{Artist: t.Artist, Title: t.Title, Duration: t.Duration})
		if err != nil {
			return err
		}
		m.log.Info("source choisie", "track", t.Artist+" - "+t.Title, "url", r.Candidate.URL, "score", r.Score, "why", r.Why)
		t.SourceID, t.SourceURL = r.Candidate.ID, r.Candidate.URL
		m.st.SetSource(t.ID, t.SourceID, t.SourceURL)
	}

	// 2. Même source déjà téléchargée pour un autre morceau ? On réutilise le fichier.
	if t.SourceID != "" {
		if other, _ := m.st.ReadyBySource(t.SourceID); other != nil && other.ID != t.ID && fileExists(other.FilePath) {
			return m.st.MarkReady(t.ID, other.FilePath, other.CoverPath)
		}
	}

	// 3. Téléchargement dans un dossier temporaire
	raw, err := m.res.Download(ctx, t.SourceURL, filepath.Join(m.tmpDir(), itoa(t.ID)))
	if err != nil {
		return err
	}
	defer os.Remove(raw)

	// 4. Cover, tags, rangement dans la bibliothèque
	cover := m.fetchCover(ctx, t)
	final, err := m.place(ctx, raw, t, cover)
	if err != nil {
		return err
	}
	return m.st.MarkReady(t.ID, final, cover)
}
