// Package config lit la configuration depuis les variables d'environnement.
package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	Addr        string // adresse d'écoute HTTP
	DataDir     string // base SQLite, covers, fichiers temporaires
	MusicDir    string // bibliothèque audio
	YtDlp       string // binaire yt-dlp
	FFmpeg      string // binaire ffmpeg
	CookiesFrom string // navigateur dont yt-dlp lit les cookies (firefox, chrome, edge...), optionnel
	CookiesFile string // ou fichier cookies.txt, optionnel
	LastFMKey   string // optionnel : active les recommandations Last.fm
	Country     string // code pays pour les charts (fr, us...)
	Workers     int    // téléchargements simultanés
	AutoCharts  int    // nb de titres de chaque chart téléchargés automatiquement (0 = désactivé)
}

func Load() Config {
	data := absPath(env("SPOOL_DATA", "data"))
	return Config{
		Addr:        env("SPOOL_ADDR", ":8484"),
		DataDir:     data,
		MusicDir:    absPath(env("SPOOL_MUSIC", filepath.Join(data, "music"))),
		YtDlp:       env("SPOOL_YTDLP", "yt-dlp"),
		FFmpeg:      env("SPOOL_FFMPEG", "ffmpeg"),
		CookiesFrom: env("SPOOL_COOKIES_FROM", ""),
		CookiesFile: env("SPOOL_COOKIES_FILE", ""),
		LastFMKey:   env("LASTFM_API_KEY", ""),
		Country:     env("SPOOL_COUNTRY", "fr"),
		Workers:     envInt("SPOOL_WORKERS", 2),
		AutoCharts:  envInt("SPOOL_AUTOCHARTS", 20),
	}
}

// absPath rend un chemin absolu : les fichiers sont enregistrés en base avec leur chemin complet,
// ils restent donc retrouvables même si Spool est lancé depuis un autre dossier.
func absPath(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}
