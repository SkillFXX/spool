// Package match regroupe la logique "intelligente" d'identité et de scoring :
//   - Key : identité normalisée d'un morceau (évite les doublons en bibliothèque)
//   - Score : note d'un résultat YouTube/SoundCloud pour choisir la bonne version audio
package match

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var (
	// Parenthèses sans incidence sur l'identité : "(feat. X)", "(Remastered 2011)"...
	// Les autres ("Live", "Remix", "Acoustic") sont conservées : ce sont d'autres versions.
	neutralBrackets = regexp.MustCompile(`(?i)\s*[\(\[][^)\]]*\b(feat\.?|ft\.?|featuring|with|remaster(ed)?|deluxe|explicit|radio edit|single version|album version|bonus track)\b[^)\]]*[\)\]]`)
	dashSuffix      = regexp.MustCompile(`(?i)\s+-\s+(remaster(ed)?( \d{4})?|\d{4} remaster(ed)?|radio edit|single version|album version)\s*$`)
	featTail        = regexp.MustCompile(`(?i)\s+(feat\.?|ft\.?|featuring)\s+.*$`)
	artistSplit     = regexp.MustCompile(`(?i)\s*(,|&|\+|\bfeat\.?\b|\bft\.?\b|\bx\b|\band\b)\s*`)
	nonWord         = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// Normalize met en minuscules, retire accents et ponctuation.
func Normalize(s string) string {
	// Un transformer garde un état interne : il ne doit jamais être partagé entre goroutines.
	accents := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	folded, _, err := transform.String(accents, s)
	if err != nil {
		folded = s
	}
	folded = strings.ToLower(folded)
	return strings.TrimSpace(nonWord.ReplaceAllString(folded, " "))
}

// CleanTitle retire les mentions neutres (feat., remaster...) d'un titre.
func CleanTitle(t string) string {
	t = neutralBrackets.ReplaceAllString(t, "")
	t = dashSuffix.ReplaceAllString(t, "")
	t = featTail.ReplaceAllString(t, "")
	return strings.TrimSpace(t)
}

// PrimaryArtist garde le premier artiste d'une liste "A, B & C".
func PrimaryArtist(a string) string {
	return strings.TrimSpace(artistSplit.Split(a, 2)[0])
}

// Key est l'identité d'un morceau : même clé = même morceau.
func Key(artist, title string) string {
	return Normalize(PrimaryArtist(artist)) + "|" + Normalize(CleanTitle(title))
}

// Tokens découpe un texte en mots normalisés.
func Tokens(s string) []string {
	n := Normalize(s)
	if n == "" {
		return nil
	}
	return strings.Fields(n)
}
