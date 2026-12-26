package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testDeezer(t *testing.T, h http.HandlerFunc) (*Deezer, *httptest.Server) {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	d := NewDeezer()
	d.base = srv.URL
	d.cooldown = 200 * time.Millisecond
	return d, srv
}

// Des appels identiques en même temps ne font qu'une requête, et le suivant vient de la mémoire.
func TestDeezerDedupAndCache(t *testing.T) {
	var hits atomic.Int32
	d, _ := testDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond)
		fmt.Fprint(w, `{"data":[]}`)
	})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out trackList
			if err := d.get(context.Background(), "/search", limitQ(5), &out); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var out trackList
	d.get(context.Background(), "/search", limitQ(5), &out)
	if n := hits.Load(); n != 1 {
		t.Fatalf("21 appels identiques : %d requêtes réelles, 1 attendue", n)
	}
}

// Quota dépassé (code 4) : pause puis un nouvel essai, sans erreur pour l'appelant.
func TestDeezerQuotaRetry(t *testing.T) {
	var hits atomic.Int32
	d, _ := testDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			fmt.Fprint(w, `{"error":{"type":"Exception","message":"Quota limit exceeded","code":4}}`)
			return
		}
		fmt.Fprint(w, `{"data":[]}`)
	})
	var out trackList
	t0 := time.Now()
	if err := d.get(context.Background(), "/x", nil, &out); err != nil {
		t.Fatalf("le nouvel essai aurait dû réussir : %v", err)
	}
	if hits.Load() != 2 || time.Since(t0) < 150*time.Millisecond {
		t.Fatalf("attendu : 2 requêtes séparées par la pause (hits=%d, durée=%v)", hits.Load(), time.Since(t0))
	}
}

// Des URL toutes différentes : la cadence ne dépasse jamais ~8 requêtes/s (rafale de 4 comprise).
func TestDeezerRateLimit(t *testing.T) {
	var hits atomic.Int32
	d, _ := testDeezer(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"data":[]}`)
	})
	var wg sync.WaitGroup
	t0 := time.Now()
	for i := 0; i < 28; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out trackList
			d.get(context.Background(), fmt.Sprintf("/artist/%d", i), nil, &out)
		}()
	}
	wg.Wait()
	// 28 requêtes : 4 de rafale + 24 à 8/s = au moins 3 s
	if el := time.Since(t0); el < 2800*time.Millisecond {
		t.Fatalf("28 requêtes en %v : trop rapide, la limite n'est pas respectée", el)
	}
	if hits.Load() != 28 {
		t.Fatalf("%d requêtes reçues, 28 attendues", hits.Load())
	}
}
