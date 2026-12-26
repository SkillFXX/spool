package lyrics

import "testing"

func TestParseLRC(t *testing.T) {
	lines := ParseLRC("[ar:Keen' V]\r\n[00:14.01] Faut pas les écouter\n[01:02.5] B\n[00:05.00][00:50.20] Refrain\n[00:30] \nn'importe quoi\n")
	want := []Line{{5, "Refrain"}, {14.01, "Faut pas les écouter"}, {30, ""}, {50.2, "Refrain"}, {62.5, "B"}}
	if len(lines) != len(want) {
		t.Fatalf("%d lignes, attendu %d : %+v", len(lines), len(want), lines)
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("ligne %d : %+v, attendu %+v", i, lines[i], w)
		}
	}
}

func TestPickPrefersSyncedAndRightDuration(t *testing.T) {
	recs := []record{
		{TrackName: "Les Mots", ArtistName: "Keen'V", Duration: 230, Synced: "[00:01.00] x"},        // mauvaise durée
		{TrackName: "Les Mots (Live)", ArtistName: "Keen'V", Duration: 197, Synced: "[00:01.00] x"}, // autre titre
		{TrackName: "Les mots", ArtistName: "Autre", Duration: 197, Synced: "[00:01.00] x"},         // autre artiste
		{TrackName: "Les mots", ArtistName: "Keen'V", Duration: 197, Plain: "texte"},
		{TrackName: "Les Mots", ArtistName: "Keen’V", Duration: 198, Synced: "[00:01.00] ok"},
	}
	got, ok := pick(recs, "Keen' V", "Les mots", 197)
	if !ok || got.Synced != "[00:01.00] ok" {
		t.Fatalf("mauvais choix : %+v (ok=%v)", got, ok)
	}
	if _, ok := pick(recs[:3], "Keen' V", "Les mots", 197); ok {
		t.Fatal("aucun résultat valable n'aurait dû être choisi")
	}
}
