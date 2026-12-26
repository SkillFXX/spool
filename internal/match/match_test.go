package match

import "testing"

func TestKeyDedupe(t *testing.T) {
	same := [][2]string{
		{"Daft Punk|Get Lucky (feat. Pharrell Williams)", "Daft Punk|Get Lucky"},
		{"Queen|Bohemian Rhapsody - Remastered 2011", "Queen|Bohemian Rhapsody"},
		{"Stromae|Papaoutai", "STROMAE|papaoutai"},
		{"Beyoncé|Halo", "Beyonce|Halo"},
		{"Orelsan, Gringe|La quête", "Orelsan|La quête"},
	}
	for _, p := range same {
		a, b := splitPair(p[0]), splitPair(p[1])
		if Key(a[0], a[1]) != Key(b[0], b[1]) {
			t.Errorf("%q et %q devraient avoir la même clé (%q vs %q)", p[0], p[1], Key(a[0], a[1]), Key(b[0], b[1]))
		}
	}
	if Key("Queen", "Bohemian Rhapsody") == Key("Queen", "Bohemian Rhapsody (Live)") {
		t.Error("la version Live doit rester distincte")
	}
}

func splitPair(s string) [2]string {
	for i := range s {
		if s[i] == '|' {
			return [2]string{s[:i], s[i+1:]}
		}
	}
	return [2]string{"", s}
}

func TestScorePicksAudioOverClip(t *testing.T) {
	w := Want{Artist: "Stromae", Title: "Papaoutai", Duration: 232}
	cands := []Candidate{
		{ID: "clip", Title: "Stromae - Papaoutai (Official Music Video)", Channel: "Stromae", Duration: 233},
		{ID: "live", Title: "Stromae - Papaoutai (Live)", Channel: "Stromae", Duration: 260},
		{ID: "slow", Title: "Papaoutai (slowed + reverb)", Channel: "xxx", Duration: 300},
		{ID: "topic", Title: "Papaoutai", Channel: "Stromae - Topic", Duration: 232},
	}
	best, bestScore := "", -1000.0
	for _, c := range cands {
		if s, _ := Score(w, c); s > bestScore {
			best, bestScore = c.ID, s
		}
	}
	if best != "topic" {
		t.Fatalf("attendu topic, obtenu %s", best)
	}
	if bestScore < MinScore {
		t.Fatalf("le bon résultat doit dépasser MinScore, score=%v", bestScore)
	}
	// le clip seul ne doit pas être accepté
	if s, _ := Score(w, cands[0]); s >= MinScore {
		t.Errorf("le clip ne devrait pas passer le seuil, score=%v", s)
	}
}

func TestScoreWantedLive(t *testing.T) {
	w := Want{Artist: "Nirvana", Title: "Come as You Are (Live)", Duration: 220}
	s, _ := Score(w, Candidate{Title: "Nirvana - Come as You Are (Live)", Channel: "Nirvana", Duration: 220})
	if s < MinScore {
		t.Errorf("une version Live demandée ne doit pas être pénalisée, score=%v", s)
	}
}

// Régression : Normalize est appelé en parallèle (chart Apple) et ne doit pas paniquer.
func TestNormalizeConcurrent(t *testing.T) {
	done := make(chan struct{})
	for i := 0; i < 16; i++ {
		go func() {
			for j := 0; j < 2000; j++ {
				Key("Beyoncé", "Halo (Remastered)")
				Key("L2B", "Dedans")
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 16; i++ {
		<-done
	}
}

func TestScoreOfficialChannelBeatsFanUpload(t *testing.T) {
	w := Want{Artist: "Keen' V", Title: "Petite Emilie", Duration: 203}
	official := Candidate{Title: "KEEN'V - Petite Emilie", Channel: "Keen'v", Duration: 212, Source: "youtube", Verified: true, Views: 24_000_000}
	fan := Candidate{Title: "Petite Emilie - Keen'v", Channel: "Black Canary", Duration: 203, Source: "youtube", Views: 237_000}
	piano := Candidate{Title: "Petite Emilie - Keen'V (piano add)", Channel: "Arnaud Braun", Duration: 203, Source: "soundcloud"}
	so, _ := Score(w, official)
	sf, _ := Score(w, fan)
	sp, _ := Score(w, piano)
	if so <= sf {
		t.Errorf("la chaîne officielle (%v) devrait battre l'envoi d'un fan (%v)", so, sf)
	}
	if sp >= MinScore {
		t.Errorf("la version piano (%v) devrait passer sous le seuil %d", sp, MinScore)
	}
}
