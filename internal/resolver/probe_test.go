package resolver

import (
	"context"
	"fmt"
	"os"
	"sort"
	"testing"

	"spool/internal/match"
)

// Sonde manuelle (réseau) : SPOOL_PROBE=chemin\yt-dlp.exe go test ./internal/resolver -run Probe -v
func TestProbe(t *testing.T) {
	bin := os.Getenv("SPOOL_PROBE")
	if bin == "" {
		t.Skip("sonde manuelle")
	}
	r := New(bin, "", os.Getenv("SPOOL_COOKIES_FILE"))
	for _, w := range []match.Want{
		{Artist: "Keen' V", Title: "À l'horizontale", Duration: 226},
		{Artist: "Keen' V", Title: "Petite Emilie", Duration: 203},
		{Artist: "Keen' V", Title: "Les mots", Duration: 197},
	} {
		fmt.Printf("\n=== %s - %s (%ds)\n", w.Artist, w.Title, w.Duration)
		var all []Result
		for _, q := range queries(w) {
			cands, err := r.search(context.Background(), q.prefix, q.text)
			if err != nil {
				fmt.Println("erreur:", err)
				continue
			}
			for _, c := range cands {
				s, why := match.Score(w, c)
				all = append(all, Result{c, s, why})
			}
		}
		sort.Slice(all, func(i, j int) bool { return all[i].Score > all[j].Score })
		for i, a := range all {
			if i >= 6 {
				break
			}
			fmt.Printf("%4.0f  %-11s %-28.28s %-45.45s %3.0fs\n", a.Score, a.Candidate.Source, a.Candidate.Channel, a.Candidate.Title, a.Candidate.Duration)
		}
	}
}
