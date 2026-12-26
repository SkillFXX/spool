package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"spool/internal/cleaner"
	"strings"

	"spool/internal/auth"
	"spool/internal/model"
	"spool/internal/store"
)

// ---- santé des services ----

func (s *Server) adminHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Health.Run(r.Context()))
}

// ---- bibliothèque téléchargée ----

type adminTrack struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Album   string `json:"album"`
	Size    int64  `json:"size"`   // octets ; -1 si le fichier a disparu du disque
	Path    string `json:"path"`   // relatif au dossier musique
	Format  string `json:"format"` // m4a, opus...
	AddedAt int64  `json:"addedAt"`
	Plays   int    `json:"plays"`
}

func (s *Server) adminLibrary(w http.ResponseWriter, r *http.Request) {
	tracks, err := s.st.ReadyTracks()
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	var total, missing int64
	out := make([]adminTrack, 0, len(tracks))
	for _, t := range tracks {
		size := int64(-1)
		if st, err := os.Stat(t.FilePath); err == nil {
			size = st.Size()
			total += size
		} else {
			missing++
		}
		rel, err := filepath.Rel(s.Cfg.MusicDir, t.FilePath)
		if err != nil {
			rel = t.FilePath
		}
		out = append(out, adminTrack{t.ID, t.Title, t.Artist, t.Album, size, filepath.ToSlash(rel),
			strings.TrimPrefix(strings.ToLower(filepath.Ext(t.FilePath)), "."), t.AddedAt, t.PlayCount})
	}
	active, _ := s.st.Active()
	failed, _ := s.st.Failed()
	abs, _ := filepath.Abs(s.Cfg.MusicDir)
	writeJSON(w, map[string]any{
		"tracks": out, "count": len(out), "bytes": total, "missing": missing,
		"musicDir": abs, "dataBytes": dirSize(s.Cfg.DataDir, s.Cfg.MusicDir),
		"active": len(active), "failed": s.failedList(failed),
	})
}

type failedTrack struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Error  string `json:"error"`
}

func (s *Server) failedList(ts []*model.Track) []failedTrack {
	out := make([]failedTrack, 0, len(ts))
	for _, t := range ts {
		out = append(out, failedTrack{t.ID, t.Title, t.Artist, t.Error})
	}
	return out
}

// dirSize additionne la taille d'un dossier en ignorant un sous-dossier (la musique, comptée à part).
func dirSize(dir, skip string) int64 {
	skipAbs, _ := filepath.Abs(skip)
	var n int64
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if abs, _ := filepath.Abs(p); d.IsDir() && abs == skipAbs {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// adminDeleteTrack supprime le fichier d'un morceau (il pourra être retéléchargé s'il est relancé).
func (s *Server) adminDeleteTrack(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	t, _ := s.st.Track(id)
	if t == nil {
		http.NotFound(w, r)
		return
	}
	// Le fichier peut être partagé par plusieurs morceaux (même source) : on ne l'efface que s'il n'est plus utilisé.
	if t.FilePath != "" && s.st.FileUsers(t.FilePath) <= 1 {
		if err := os.Remove(t.FilePath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	if err := s.st.ClearFile(id); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- comptes ----

type adminUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	CreatedAt int64  `json:"createdAt"`
	Playlists int    `json:"playlists"`
	Likes     int    `json:"likes"`
	Plays     int    `json:"plays"`
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	us, err := s.st.Users()
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]adminUser, 0, len(us))
	for _, u := range us {
		out = append(out, adminUser{u.ID, u.Username, u.Role, u.CreatedAt, u.Playlists, u.Likes, u.Plays})
	}
	writeJSON(w, out)
}

func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		credentials
		Role string `json:"role"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, http.StatusBadRequest, errors.New("requête invalide"))
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if body.Role != "admin" {
		body.Role = "user"
	}
	id, err := s.createAccount(body.credentials, body.Role)
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, store.ErrExists) {
			code = http.StatusConflict
		}
		fail(w, code, err)
		return
	}
	writeJSON(w, map[string]int64{"id": id})
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	target, _ := s.st.UserByID(id)
	if target == nil {
		http.NotFound(w, r)
		return
	}
	var body struct {
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, http.StatusBadRequest, errors.New("requête invalide"))
		return
	}
	if body.Role != "" && body.Role != target.Role {
		if body.Role != "admin" && body.Role != "user" {
			fail(w, http.StatusBadRequest, errors.New("rôle invalide"))
			return
		}
		if target.Role == "admin" { // il doit toujours rester un administrateur
			if n, _ := s.st.AdminCount(); n <= 1 {
				fail(w, http.StatusConflict, errors.New("c'est le dernier administrateur"))
				return
			}
		}
		if err := s.st.SetUserRole(id, body.Role); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	if body.Password != "" {
		if err := auth.ValidatePassword(body.Password); err != nil {
			fail(w, http.StatusBadRequest, err)
			return
		}
		hash, err := auth.HashPassword(body.Password)
		if err == nil {
			err = s.st.SetUserPassword(id, hash)
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	target, _ := s.st.UserByID(id)
	if target == nil {
		http.NotFound(w, r)
		return
	}
	if id == userOf(r).ID {
		fail(w, http.StatusConflict, errors.New("tu ne peux pas supprimer ton propre compte"))
		return
	}
	if target.Role == "admin" {
		if n, _ := s.st.AdminCount(); n <= 1 {
			fail(w, http.StatusConflict, errors.New("c'est le dernier administrateur"))
			return
		}
	}
	if err := s.st.DeleteUser(id); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- nettoyage automatique du disque ----

func (s *Server) adminGC(w http.ResponseWriter, r *http.Request) {
	preview, err := s.Cleaner.Run(true) // aperçu : ce qui serait supprimé maintenant
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"settings": s.Cleaner.Settings(), "preview": preview, "last": s.Cleaner.Last()})
}

func (s *Server) adminGCSave(w http.ResponseWriter, r *http.Request) {
	var in cleaner.Settings
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Cleaner.Save(in); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	s.adminGC(w, r)
}

func (s *Server) adminGCRun(w http.ResponseWriter, r *http.Request) {
	rep, err := s.Cleaner.Run(false)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, rep)
}
