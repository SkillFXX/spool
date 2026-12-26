// Package model contient les types partagés entre toutes les couches.
package model

// Meta décrit un morceau tel que connu d'un catalogue externe (Deezer...).
// Il n'est pas forcément dans la bibliothèque locale.
type Meta struct {
	DZID       int64
	ISRC       string
	Title      string
	Artist     string
	ArtistDZID int64
	Album      string
	Year       int
	Duration   int // secondes
	BPM        int
	CoverURL   string
}

// États possibles d'un morceau de la bibliothèque.
const (
	StatusMissing     = "missing"     // connu, jamais demandé
	StatusQueued      = "queued"      // en file de téléchargement
	StatusDownloading = "downloading" // en cours
	StatusReady       = "ready"       // fichier local disponible
	StatusFailed      = "failed"      // échec (voir Error)
)

// Track est un morceau enregistré en base.
type Track struct {
	ID         int64
	DZID       int64
	ISRC       string
	Key        string // identité normalisée "artiste|titre", sert à dédoublonner
	Title      string
	Artist     string
	ArtistDZID int64
	Album      string
	Year       int
	Duration   int
	BPM        int
	CoverURL   string
	CoverPath  string
	FilePath   string
	SourceID   string // identifiant de la vidéo/piste source (dédoublonnage des téléchargements)
	SourceURL  string
	Status     string
	Error      string
	Attempts   int
	PlayCount  int
	LastPlayed int64
	AddedAt    int64
}

// Meta renvoie la vue "catalogue" d'un morceau local.
func (t *Track) Meta() Meta {
	return Meta{DZID: t.DZID, ISRC: t.ISRC, Title: t.Title, Artist: t.Artist, ArtistDZID: t.ArtistDZID,
		Album: t.Album, Year: t.Year, Duration: t.Duration, BPM: t.BPM, CoverURL: t.CoverURL}
}
