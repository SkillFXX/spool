package match

import (
	"fmt"
	"math"
	"strings"
)

// Want est le morceau recherché (vient du catalogue, donc fiable).
type Want struct {
	Artist   string
	Title    string
	Duration int // secondes, 0 si inconnu
}

// Candidate est un résultat de recherche vidéo/audio.
type Candidate struct {
	ID       string
	Title    string
	Channel  string
	URL      string
	Duration float64
	Source   string // "youtube", "soundcloud"
	Verified bool   // chaîne certifiée par la plateforme (artiste, label)
	Views    int64
}

// Mots qui trahissent une autre version que l'audio original, avec leur pénalité.
// Ignorés si le mot figure aussi dans le titre recherché (ex : on veut vraiment le "Live").
var penalties = map[string]float64{
	"live": 40, "remix": 40, "cover": 40, "karaoke": 50, "instrumental": 40,
	"sped up": 40, "speed up": 40, "slowed": 40, "reverb": 30, "nightcore": 50, "8d": 40,
	"bass boosted": 40, "reaction": 50, "tutorial": 50, "mashup": 40, "full album": 60,
	"teaser": 40, "trailer": 40, "shorts": 30, "acoustic": 25, "piano version": 40,
	"official video": 30, "music video": 30, "clip officiel": 30, "clip": 30, "video": 20,
	"mix": 20, "concert": 40, "performance": 30, "behind the scenes": 50,
	"extrait": 40, "extract": 40, "snippet": 40, "preview": 40, "edit": 20, "piano": 30, "mp3": 40, "www": 40,
	"versions": 25, "demo": 30, "lyrics": 5, "non officiel": 40, "unofficial": 40,
}

// Mots courants qui ne signalent pas une autre version : ignorés dans le décompte des « mots en trop ».
var harmless = map[string]bool{"official": true, "audio": true, "officiel": true, "officielle": true, "hd": true, "hq": true,
	"original": true, "version": true, "album": true, "single": true, "lyrics": true, "paroles": true, "ft": true, "feat": true,
	"featuring": true, "with": true, "avec": true, "topic": true, "provided": true, "by": true}

// MinScore est le score en dessous duquel on préfère échouer plutôt que télécharger une mauvaise version.
const MinScore = 50

// GoodScore est un score suffisant pour arrêter la recherche sans essayer d'autres requêtes.
const GoodScore = 85

// Score note un candidat (plus haut = meilleur) et explique pourquoi.
func Score(w Want, c Candidate) (float64, []string) {
	var s float64
	var why []string
	add := func(v float64, reason string) {
		s += v
		why = append(why, fmt.Sprintf("%+.0f %s", v, reason))
	}

	ct := " " + Normalize(c.Title) + " "
	wt := " " + Normalize(CleanTitle(w.Title)) + " "
	channel := Normalize(c.Channel)
	artist := Normalize(PrimaryArtist(w.Artist))

	// 1. Durée : le signal le plus fiable (un clip vidéo a presque toujours une intro/outro).
	if w.Duration > 0 && c.Duration > 0 {
		d := math.Abs(float64(w.Duration) - c.Duration)
		switch {
		case d <= 2:
			add(40, "durée identique")
		case d <= 5:
			add(30, "durée proche")
		case d <= 10:
			add(10, "durée approchante")
		case d <= 20:
			add(-15, "durée différente")
		default:
			add(-60, "durée incompatible")
		}
	}
	if c.Duration > 720 && w.Duration < 480 {
		add(-50, "trop long (mix/album ?)")
	}

	// 2. Titre : part des mots du titre recherché présents dans le résultat.
	if toks := Tokens(w.Title); len(toks) > 0 {
		found := 0
		for _, t := range Tokens(CleanTitle(w.Title)) {
			if strings.Contains(ct, " "+t+" ") {
				found++
			}
		}
		n := len(Tokens(CleanTitle(w.Title)))
		if n > 0 {
			add(30*float64(found)/float64(n), "mots du titre")
		}
	}

	// 3. Artiste : dans le titre ou dans le nom de la chaîne.
	if artist != "" && (strings.Contains(ct, " "+artist+" ") || strings.Contains(channel, artist)) {
		add(20, "artiste")
	}

	// 4. Chaînes "Topic" = audio officiel généré par YouTube, idéal.
	if strings.HasSuffix(channel, " topic") {
		add(30, "chaîne Topic")
	}
	if strings.Contains(ct, " official audio ") || strings.Contains(ct, " audio officiel ") {
		add(15, "audio officiel")
	} else if strings.Contains(ct, " audio ") {
		add(8, "audio")
	}

	// 5. Fiabilité de la source : une chaîne certifiée qui porte le nom de l'artiste est presque toujours
	// la bonne ; sinon, les vues départagent les envois de fans.
	if c.Verified {
		if artist != "" && strings.Contains(channel, artist) {
			add(30, "chaîne officielle de l'artiste")
		} else {
			add(8, "chaîne certifiée")
		}
	}
	switch {
	case c.Views >= 1_000_000:
		add(10, "très écouté")
	case c.Views >= 100_000:
		add(6, "écouté")
	case c.Views >= 10_000:
		add(3, "quelques écoutes")
	}
	if c.Source == "soundcloud" {
		add(-10, "SoundCloud : souvent des montages d'internautes")
	}
	// Mots en trop dans le titre (ex : « piano add », « versions 2015 ») : signe d'une version modifiée.
	if extra := extraWords(w, c); extra > 0 {
		add(-math.Min(float64(extra)*5, 20), fmt.Sprintf("%d mot(s) en trop dans le titre", extra))
	}

	// 6. Pénalités sur les autres versions.
	for word, p := range penalties {
		key := " " + word + " "
		if strings.Contains(ct, key) && !strings.Contains(wt, key) {
			add(-p, "mot suspect : "+word)
		}
	}
	return s, why
}

// extraWords compte les mots du titre de la vidéo qui ne viennent ni de l'artiste, ni du titre voulu,
// ni de la liste des mots anodins. Les pénalités déjà listées ne sont pas comptées deux fois.
func extraWords(w Want, c Candidate) int {
	known := map[string]bool{}
	for _, t := range Tokens(w.Title) {
		known[t] = true
	}
	for _, t := range Tokens(CleanTitle(w.Title)) {
		known[t] = true
	}
	for _, t := range Tokens(w.Artist) {
		known[t] = true
	}
	n := 0
	for _, t := range Tokens(c.Title) {
		if known[t] || harmless[t] || penalizedWord(t) || len(t) < 2 {
			continue
		}
		if t[0] >= '0' && t[0] <= '9' && len(t) != 4 { // numéros, durées…
			continue
		}
		n++
	}
	return n
}

func penalizedWord(t string) bool { _, ok := penalties[t]; return ok }
