package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"spool/internal/auth"
	"spool/internal/store"
)

const (
	cookieName  = "spool_session"
	sessionTTL  = 30 * 24 * time.Hour
	failedDelay = 600 * time.Millisecond // ralentit les essais de mots de passe
)

var usernameRe = regexp.MustCompile(`^[\p{L}\p{N}._-]{3,32}$`)

// Hash d'un mot de passe bidon : on le compare quand le compte n'existe pas, pour que la
// réponse prenne le même temps et ne révèle pas quels comptes existent.
var dummyHash, _ = auth.HashPassword("spool-dummy-password")

type ctxKey struct{}

func userOf(r *http.Request) *store.User { u, _ := r.Context().Value(ctxKey{}).(*store.User); return u }

// currentUser retrouve le compte d'après le cookie de session, ou nil.
func (s *Server) currentUser(r *http.Request) *store.User {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return nil
	}
	u, _ := s.st.SessionUser(auth.HashToken(c.Value))
	return u
}

// user protège une route : connecté obligatoire.
func (s *Server) user(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.currentUser(r)
		if u == nil {
			http.Error(w, "non connecté", http.StatusUnauthorized)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	}
}

// admin protège une route : administrateur obligatoire.
func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return s.user(func(w http.ResponseWriter, r *http.Request) {
		if !userOf(r).IsAdmin() {
			http.Error(w, "réservé à l'administrateur", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

type userDTO struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func toUserDTO(u *store.User) *userDTO {
	if u == nil {
		return nil
	}
	return &userDTO{u.ID, u.Username, u.Role}
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, uid int64) error {
	token, hash := auth.NewToken()
	exp := time.Now().Add(sessionTTL)
	if err := s.st.CreateSession(hash, uid, exp); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", Expires: exp, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
	return nil
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func readCredentials(r *http.Request) (credentials, error) {
	var c credentials
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16)).Decode(&c); err != nil {
		return c, errors.New("requête invalide")
	}
	c.Username = strings.TrimSpace(c.Username)
	return c, nil
}

// me : qui suis-je ? Sert aussi à savoir s'il faut afficher l'écran de première installation.
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	n, _ := s.st.UserCount()
	writeJSON(w, map[string]any{"user": toUserDTO(s.currentUser(r)), "needsSetup": n == 0})
}

// setup crée le premier compte, administrateur, et lui rattache les données d'avant les comptes.
// Impossible dès qu'un compte existe.
func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	if n, _ := s.st.UserCount(); n > 0 {
		fail(w, http.StatusForbidden, errors.New("l'installation est déjà faite"))
		return
	}
	c, err := readCredentials(r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	id, err := s.createAccount(c, "admin")
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if err := s.st.AdoptLegacyData(id); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.startSession(w, r, id); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	u, _ := s.st.UserByID(id)
	writeJSON(w, map[string]any{"user": toUserDTO(u)})
}

// createAccount valide les champs puis crée le compte.
func (s *Server) createAccount(c credentials, role string) (int64, error) {
	if !usernameRe.MatchString(c.Username) {
		return 0, errors.New("nom d'utilisateur : 3 à 32 caractères (lettres, chiffres, . _ -)")
	}
	if err := auth.ValidatePassword(c.Password); err != nil {
		return 0, err
	}
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		return 0, err
	}
	return s.st.CreateUser(c.Username, hash, role)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	c, err := readCredentials(r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	u, hash, err := s.st.UserByName(c.Username)
	if u == nil {
		hash = dummyHash
	}
	if err != nil || u == nil || !auth.CheckPassword(hash, c.Password) {
		time.Sleep(failedDelay)
		fail(w, http.StatusUnauthorized, errors.New("identifiants incorrects"))
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"user": toUserDTO(u)})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.st.DeleteSession(auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	w.WriteHeader(http.StatusNoContent)
}

// changePassword : l'utilisateur change son propre mot de passe (les autres appareils sont déconnectés).
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var body struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, http.StatusBadRequest, errors.New("requête invalide"))
		return
	}
	_, hash, _ := s.st.UserByName(u.Username)
	if !auth.CheckPassword(hash, body.Current) {
		time.Sleep(failedDelay)
		fail(w, http.StatusUnauthorized, errors.New("mot de passe actuel incorrect"))
		return
	}
	if err := auth.ValidatePassword(body.New); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	newHash, err := auth.HashPassword(body.New)
	if err == nil {
		err = s.st.SetUserPassword(u.ID, newHash)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil { // reconnecte cet appareil
		fail(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
