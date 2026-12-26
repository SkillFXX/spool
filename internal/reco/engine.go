// Package reco calcule les recommandations en croisant plusieurs signaux.
//
// Pour un morceau de départ ("seed"), chaque source propose des candidats avec un poids.
// Un morceau proposé par plusieurs sources cumule leurs poids : c'est le consensus qui gagne.
//
//	Source                                      Poids   Nécessite
//	Tes habitudes : ce qui suit ce morceau       1.5    historique d'écoute local
//	Last.fm : titres similaires                  1.2    clé API (optionnelle)
//	Deezer : radio de l'artiste                  1.0    -
//	Deezer : tops des artistes similaires        0.8    -
//	Deezer : tops du même artiste                0.5    -
//
// Les candidats n'ont pas besoin d'être dans la bibliothèque : ils sont téléchargés à la demande.
package reco

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"spool/internal/catalog"
	"spool/internal/match"
	"spool/internal/model"
	"spool/internal/store"
)

type Candidate struct {
	Meta   model.Meta
	Score  float64
	Reason string // explication affichée à l'utilisateur
}

type Engine struct {
	st  *store.Store
	dz  *catalog.Deezer
	lfm *catalog.LastFM // peut être nil

	mu    sync.Mutex
	cache map[cacheKey]cacheEntry
	mixes map[int64]cacheEntry // mix du jour, par compte
}

// Le résultat dépend du compte (titres déjà écoutés exclus), donc la clé aussi.
type cacheKey struct{ uid, seed int64 }

type cacheEntry struct {
	at   time.Time
	list []Candidate
}

const (
	cacheTTL = 20 * time.Minute
	mixTTL   = 30 * time.Minute // un « mix du jour » n'a pas à changer à chaque visite
)

func New(st *store.Store, dz *catalog.Deezer, lfm *catalog.LastFM) *Engine {
	return &Engine{st: st, dz: dz, lfm: lfm, cache: map[cacheKey]cacheEntry{}, mixes: map[int64]cacheEntry{}}
}

// pool accumule les candidats de plusieurs sources, de façon concurrente.
type pool struct {
	mu   sync.Mutex
	by   map[string]*Candidate
	skip map[string]bool
}

func newPool(skip map[string]bool) *pool { return &pool{by: map[string]*Candidate{}, skip: skip} }

func (p *pool) add(m model.Meta, weight float64, reason string) {
	key := match.Key(m.Artist, m.Title)
	if p.skip[key] || m.Title == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.by[key]; ok {
		c.Score += weight
		return
	}
	p.by[key] = &Candidate{Meta: m, Score: weight, Reason: reason}
}

// ranked trie par score et limite à 2 titres par artiste (diversité).
func (p *pool) ranked(n int) []Candidate {
	all := make([]Candidate, 0, len(p.by))
	for _, c := range p.by {
		all = append(all, *c)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	perArtist := map[string]int{}
	var out []Candidate
	for _, c := range all {
		a := match.Normalize(match.PrimaryArtist(c.Meta.Artist))
		if perArtist[a] >= 2 {
			continue
		}
		perArtist[a]++
		out = append(out, c)
		if len(out) == n {
			break
		}
	}
	return out
}

// recentKeys : morceaux écoutés récemment, à ne pas reproposer.
func (e *Engine) recentKeys(uid int64, n int) map[string]bool {
	skip := map[string]bool{}
	if recent, err := e.st.RecentPlays(uid, n); err == nil {
		for _, t := range recent {
			skip[t.Key] = true
		}
	}
	return skip
}

// Next propose les n meilleurs morceaux à jouer après `seed`, pour le compte uid.
func (e *Engine) Next(ctx context.Context, uid int64, seed *model.Track, n int) ([]Candidate, error) {
	key := cacheKey{uid, seed.ID}
	e.mu.Lock()
	if c, ok := e.cache[key]; ok && time.Since(c.at) < cacheTTL && len(c.list) >= n {
		e.mu.Unlock()
		return c.list[:n], nil
	}
	e.mu.Unlock()

	skip := e.recentKeys(uid, 30)
	skip[seed.Key] = true
	p := newPool(skip)

	artistID := seed.ArtistDZID
	if artistID == 0 {
		if m, ok := e.dz.Find(ctx, seed.Artist, seed.Title); ok {
			artistID = m.ArtistDZID
		}
	}
	reasonSimilar := "Similaire à " + seed.Artist
	var wg sync.WaitGroup
	run := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }

	// 1. Habitudes locales : ce que tu as déjà enchaîné après ce morceau
	run(func() {
		fs, _ := e.st.Followers(seed.ID, 10)
		for _, f := range fs {
			p.add(f.Track.Meta(), 1.5*math.Min(float64(f.Count), 3), "Tu l'écoutes souvent après "+seed.Title)
		}
	})
	// 2. Last.fm
	if e.lfm != nil {
		run(func() {
			sims, err := e.lfm.SimilarTracks(ctx, seed.Artist, seed.Title, 15)
			if err != nil {
				return
			}
			for _, s := range sims {
				if m, ok := e.dz.Find(ctx, s.Artist, s.Title); ok {
					p.add(m, 1.2, "Les fans de "+seed.Title+" écoutent aussi")
				}
			}
		})
	}
	if artistID != 0 {
		// 3. Radio Deezer de l'artiste
		run(func() {
			ms, _ := e.dz.ArtistRadio(ctx, artistID, 25)
			for _, m := range ms {
				p.add(m, 1.0, reasonSimilar)
			}
		})
		// 4. Artistes similaires, leurs titres phares
		run(func() {
			rel, _ := e.dz.RelatedArtists(ctx, artistID, 5)
			var inner sync.WaitGroup
			for _, a := range rel {
				inner.Add(1)
				go func() {
					defer inner.Done()
					ms, _ := e.dz.ArtistTop(ctx, a.ID, 4)
					for _, m := range ms {
						p.add(m, 0.8, "Proche de "+seed.Artist+" · "+a.Name)
					}
				}()
			}
			inner.Wait()
		})
		// 5. Le même artiste
		run(func() {
			ms, _ := e.dz.ArtistTop(ctx, artistID, 8)
			for _, m := range ms {
				p.add(m, 0.5, "Plus de "+seed.Artist)
			}
		})
	}
	wg.Wait()

	// Bonus de proximité de tempo, quand les BPM sont connus (transitions fluides).
	if seed.BPM > 0 {
		for _, c := range p.by {
			if c.Meta.BPM > 0 && math.Abs(float64(c.Meta.BPM-seed.BPM))/float64(seed.BPM) < 0.08 {
				c.Score += 0.3
			}
		}
	}

	list := p.ranked(12)
	if len(list) == 0 {
		return nil, fmt.Errorf("aucune recommandation pour %s", seed.Title)
	}
	e.mu.Lock()
	e.cache[key] = cacheEntry{time.Now(), list}
	e.mu.Unlock()
	return list[:min(n, len(list))], nil
}

// DailyMix compose un mix à partir des artistes les plus écoutés : leurs titres et ceux d'artistes proches.
// Renvoie nil tant qu'il n'y a pas d'historique.
func (e *Engine) DailyMix(ctx context.Context, uid int64, n int) ([]Candidate, error) {
	e.mu.Lock()
	if c, ok := e.mixes[uid]; ok && time.Since(c.at) < mixTTL && len(c.list) >= min(n, 1) {
		e.mu.Unlock()
		return c.list[:min(n, len(c.list))], nil
	}
	e.mu.Unlock()
	list, err := e.dailyMix(ctx, uid, n)
	if err == nil && len(list) > 0 {
		e.mu.Lock()
		e.mixes[uid] = cacheEntry{time.Now(), list}
		e.mu.Unlock()
	}
	return list, err
}

func (e *Engine) dailyMix(ctx context.Context, uid int64, n int) ([]Candidate, error) {
	top, err := e.st.TopArtists(uid, 4)
	if err != nil || len(top) == 0 {
		return nil, err
	}
	p := newPool(e.recentKeys(uid, 20))
	var wg sync.WaitGroup
	for _, a := range top {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ms, _ := e.dz.ArtistTop(ctx, a.DZID, 5)
			for _, m := range ms {
				p.add(m, 1.0, "Parce que tu écoutes "+a.Name)
			}
			rel, _ := e.dz.RelatedArtists(ctx, a.DZID, 3)
			for _, r := range rel {
				ms, _ := e.dz.ArtistTop(ctx, r.ID, 3)
				for _, m := range ms {
					p.add(m, 0.7, "Dans l'esprit de "+a.Name)
				}
			}
		}()
	}
	wg.Wait()
	return p.ranked(n), nil
}
