package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"spool/internal/model"
	"spool/internal/store"
)

// Bibliothèque de 6 fichiers de 1 Mo, de plus en plus récents ; un liké et un dans une playlist.
func setup(t *testing.T) (*Cleaner, *store.Store, []int64) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	var ids []int64
	for i := 0; i < 6; i++ {
		tr, err := st.UpsertMeta(model.Meta{Title: fmt.Sprintf("T%d", i), Artist: "A", DZID: int64(100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(dir, fmt.Sprintf("%d.m4a", i))
		os.WriteFile(f, make([]byte, 1<<20), 0o644)
		if err := st.MarkReady(tr.ID, f, ""); err != nil {
			t.Fatal(err)
		}
		// i=0 : le plus ancien ; écouté il y a (6-i) jours
		old := time.Now().Add(-time.Duration(6-i) * 24 * time.Hour * 3).Unix()
		st.Exec(`UPDATE tracks SET last_played=?, added_at=? WHERE id=?`, old, old, tr.ID)
		ids = append(ids, tr.ID)
	}
	return New(st), st, ids
}

func TestEvictsOldestFirstAndKeepsProtected(t *testing.T) {
	c, st, ids := setup(t)
	uid, err := st.CreateUser("test", "x", "user")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetLike(uid, ids[0], true); err != nil { // le plus ancien est liké : intouchable
		t.Fatal(err)
	}
	pid, _ := st.CreatePlaylist(uid, "Ma liste", "user", "")
	st.AddToPlaylist(pid, ids[1]) // le deuxième est dans une playlist : intouchable
	// 6 Mo présents, limite 4 Mo → cible 3,6 Mo : il faut supprimer au moins 3 fichiers parmi les 4 éligibles
	if err := c.Save(Settings{Enabled: true, MaxBytes: 4 << 20, KeepLiked: true, KeepPlaylists: true}); err == nil {
		t.Fatal("la limite minimale de 100 Mo aurait dû être refusée")
	}
	st.SetSetting("gc_enabled", "1")
	st.SetSetting("gc_max_bytes", fmt.Sprint(4<<20))
	rep, err := c.Run(false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Removed != 3 || rep.After > 3<<20+(1<<19) {
		t.Fatalf("rapport inattendu : %+v", rep)
	}
	for i, want := range []string{"ready", "ready", "missing", "missing", "missing", "ready"} {
		tr, _ := st.Track(ids[i])
		if tr.Status != want {
			t.Errorf("titre %d : %s, attendu %s", i, tr.Status, want)
		}
	}
}

func TestDryRunTouchesNothingAndGraceProtectsRecent(t *testing.T) {
	c, st, ids := setup(t)
	st.SetSetting("gc_enabled", "1")
	st.SetSetting("gc_max_bytes", "1")
	st.SetSetting("gc_keep_liked", "0")
	st.SetSetting("gc_keep_playlists", "0")
	st.Exec(`UPDATE tracks SET last_played=? WHERE id=?`, time.Now().Unix(), ids[5]) // écouté à l'instant
	rep, _ := c.Run(true)
	if rep.Removed != 5 || !rep.Dry {
		t.Fatalf("aperçu inattendu : %+v", rep)
	}
	for _, id := range ids {
		if tr, _ := st.Track(id); tr.Status != "ready" {
			t.Fatal("l'aperçu a modifié la base")
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(func() string { tr, _ := st.Track(ids[0]); return tr.FilePath }()), "0.m4a")); err != nil {
		t.Fatal("l'aperçu a supprimé un fichier")
	}
}
