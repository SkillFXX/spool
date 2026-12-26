package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotEnv(t *testing.T) {
	f := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(f, []byte("\ufeff# commentaire\nSPOOL_T_A=un\nexport SPOOL_T_B=\"deux mots\"\nSPOOL_T_C='trois'\nSPOOL_T_D=déjà\n\nn'importe quoi\n"), 0o600)
	t.Setenv("SPOOL_T_D", "terminal") // doit rester prioritaire
	for _, k := range []string{"SPOOL_T_A", "SPOOL_T_B", "SPOOL_T_C"} {
		os.Unsetenv(k)
		defer os.Unsetenv(k)
	}
	loadDotEnv(f)
	for k, want := range map[string]string{"SPOOL_T_A": "un", "SPOOL_T_B": "deux mots", "SPOOL_T_C": "trois", "SPOOL_T_D": "terminal"} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, attendu %q", k, got, want)
		}
	}
	loadDotEnv(filepath.Join(t.TempDir(), "absent")) // pas d'erreur si le fichier n'existe pas
}
