package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"spool/internal/match"
	"spool/internal/model"
)

var unsafeChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

func safeName(s string) string {
	s = strings.Trim(strings.TrimSpace(unsafeChars.ReplaceAllString(s, "_")), ". ")
	if r := []rune(s); len(r) > 100 {
		s = string(r[:100])
	}
	if s == "" {
		return "Inconnu"
	}
	return s
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func fileExists(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

var httpc = &http.Client{Timeout: 30 * time.Second}

// fetchCover télécharge la pochette (une seule fois) ; renvoie "" si indisponible.
func (m *Manager) fetchCover(ctx context.Context, t *model.Track) string {
	if t.CoverURL == "" {
		return t.CoverPath
	}
	dst := filepath.Join(m.coverDir(), itoa(t.ID)+".jpg")
	if fileExists(dst) {
		return dst
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, t.CoverURL, nil)
	resp, err := httpc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}
	f, err := os.Create(dst)
	if err != nil {
		return ""
	}
	_, err = io.Copy(f, resp.Body)
	f.Close()
	if err != nil {
		os.Remove(dst)
		return ""
	}
	return dst
}

// place écrit les tags (titre, artiste, album, année, pochette) avec ffmpeg sans ré-encoder,
// et range le fichier dans Musique/Artiste/Titre.ext. Si ffmpeg échoue, le fichier est déplacé tel quel.
func (m *Manager) place(ctx context.Context, raw string, t *model.Track, cover string) (string, error) {
	ext := filepath.Ext(raw)
	dir := filepath.Join(m.cfg.MusicDir, safeName(match.PrimaryArtist(t.Artist)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	final := filepath.Join(dir, safeName(t.Title)+ext)
	if fileExists(final) { // même nom, autre morceau : on distingue par l'identifiant
		final = filepath.Join(dir, safeName(t.Title)+" ["+itoa(t.ID)+"]"+ext)
	}

	tagged := raw + ".tagged" + ext
	if err := m.tag(ctx, raw, tagged, t, cover, ext); err == nil {
		defer os.Remove(tagged)
		return final, move(tagged, final)
	}
	return final, move(raw, final)
}

func (m *Manager) tag(ctx context.Context, in, out string, t *model.Track, cover, ext string) error {
	args := []string{"-y", "-loglevel", "error", "-i", in}
	withCover := cover != "" && (ext == ".m4a" || ext == ".mp4")
	if withCover {
		args = append(args, "-i", cover)
	}
	args = append(args, "-map", "0:a")
	if withCover {
		args = append(args, "-map", "1:v", "-disposition:v:0", "attached_pic")
	}
	args = append(args, "-c", "copy", "-map_metadata", "-1",
		"-metadata", "title="+t.Title,
		"-metadata", "artist="+t.Artist,
		"-metadata", "album="+t.Album)
	if t.Year > 0 {
		args = append(args, "-metadata", fmt.Sprintf("date=%d", t.Year))
	}
	args = append(args, out)
	if b, err := exec.CommandContext(ctx, m.cfg.FFmpeg, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, strings.TrimSpace(string(b)))
	}
	return nil
}

// move renomme, avec copie en secours (dossiers sur des volumes différents).
func move(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(src)
}
