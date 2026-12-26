<p align="center">
  <img src="docs/logo.svg" alt="Spool" width="120">
</p>

<h1 align="center">Spool</h1>

<p align="center">
  Un streaming musical <b>auto-hébergé</b>, façon Spotify, qui va chercher lui-même la musique.<br>
  Aucune bibliothèque de départ : tu cherches un titre, Spool le télécharge, le tague, le garde, et prépare la suite avant que tu en aies besoin.
</p>

## Fonctionnalités

- **Interface façon Spotify** : accueil, recherche en direct, bibliothèque, playlists, titres likés, pages artiste et album, lecteur avec file d'attente et visualiseur.
- **Téléchargement intelligent** (yt-dlp) : il choisit la version audio, jamais le clip ni le live, et ne télécharge jamais deux fois le même titre.
- **Tags automatiques** : titre, artiste, album, année, pochette et BPM, via l'API publique de Deezer.
- **Zéro attente** : les titres probables sont préparés avant la lecture, et la radio infinie enchaîne des recommandations déjà prêtes.
- **Recommandations** qui croisent tes écoutes, Deezer et Last.fm (optionnel), avec la raison affichée pour chaque proposition. Elles peuvent proposer des titres absents de ta bibliothèque.
- **Paroles synchronisées** (LRCLIB, sans clé) : bouton micro dans le lecteur, la ligne chantée est mise en avant et un clic sur une ligne y emmène la lecture.
- **Classements** (Deezer, Apple Music) sur l'accueil, rafraîchis toutes les 6 heures, à ajouter à ta bibliothèque si tu veux.
- **Comptes multiples** : chacun a ses playlists, ses likes et ses recommandations. L'administrateur voit l'état des services, la place prise et gère les utilisateurs.
- **Léger** : un seul binaire Go, SQLite, aucune dépendance à lancer en dehors de yt-dlp et ffmpeg.

## Lancer

Prérequis : [Go](https://go.dev), [Node.js](https://nodejs.org) (pour construire l'interface), [yt-dlp](https://github.com/yt-dlp/yt-dlp) et [ffmpeg](https://ffmpeg.org) dans le PATH.

```powershell
winget install yt-dlp.yt-dlp Gyan.FFmpeg   # une fois
cd web; npm install; npm run build; cd ..   # construit l'interface (Node requis), à refaire si web/ change
go run .                                    # puis http://localhost:8484
```

Pour développer l'interface avec rechargement instantané : lancer `go run .` puis, dans `web/`, `npm run dev` (http://localhost:5173, l'API est relayée vers le serveur Go).

Ou avec Docker : `docker compose up -d`.

**Plus simple qu'une commande à rallonge** : copie `.env.example` en `.env` (dans le dossier où tu lances Spool) et remplis-y tes variables. Spool le lit au démarrage ; une variable définie dans le terminal reste prioritaire. `.env` est exclu de git.

| Variable | Défaut | Rôle |
|---|---|---|
| `SPOOL_ADDR` | `:8484` | adresse d'écoute |
| `SPOOL_DATA` | `data` | base SQLite, pochettes |
| `SPOOL_MUSIC` | `data/music` | fichiers audio (`Artiste/Titre.m4a`) |
| `SPOOL_COUNTRY` | `fr` | pays des charts |
| `SPOOL_WORKERS` | `2` | téléchargements simultanés |
| `SPOOL_AUTOCHARTS` | `20` | titres téléchargés par chart, `0` pour désactiver |
| `LASTFM_API_KEY` | – | active les recommandations Last.fm (optionnel ; Last.fm exige un abonnement Pro pour créer une clé) |
| `SPOOL_COOKIES_FILE` | – | fichier `cookies.txt` pour passer l'anti-bot de YouTube (voir ci-dessous) |
| `SPOOL_COOKIES_FROM` | – | ou navigateur dont lire les cookies (`firefox`, `chrome`…) |

> **YouTube peut répondre « confirmez que vous n'êtes pas un robot ».** Fournis alors des cookies avec `SPOOL_COOKIES_FILE` ou `SPOOL_COOKIES_FROM`.
> Ils donnent accès à la session du compte : utilise **un compte Google secondaire**, garde le fichier hors du dépôt et ne le partage jamais.

## Comptes

Au premier lancement, l'interface demande de **créer le compte administrateur**. Les playlists et titres likés qui existaient avant les comptes lui sont rattachés (une copie de sauvegarde de la base est faite : `data/spool.db.bak-avant-comptes`).

- Chaque utilisateur a **ses playlists, ses likes, son historique** et donc ses propres recommandations. La musique téléchargée est commune à tous (un titre n'est jamais téléchargé deux fois).
- L'administrateur (menu de l'avatar → *Administration*) voit l'**état de tous les services** (yt-dlp, ffmpeg, cookies, YouTube, Deezer, Apple Music, Last.fm), la **musique téléchargée et la place prise**, et **gère les comptes** (créer, changer le mot de passe, passer admin, supprimer).
- Mots de passe hachés (bcrypt), session par cookie `HttpOnly` de 30 jours. Derrière un reverse proxy HTTPS, transmettre `X-Forwarded-Proto: https` pour que le cookie soit `Secure`.

## Nettoyage automatique du disque

Dans *Administration → Bibliothèque*, l'administrateur peut activer un nettoyage et fixer une taille maximale. Une fois la limite dépassée, Spool supprime les fichiers **écoutés il y a le plus longtemps** (puis les moins écoutés) jusqu'à repasser à 90 % de la limite. Il vérifie toutes les 10 minutes. Sont épargnés : ce qui a moins de 24 h, et, au choix, les titres likés et ceux des playlists. Un titre supprimé reste connu : il se retélécharge s'il est relancé.

**Les classements** (Deezer, Apple Music) vivent sur l'accueil, comme sur Spotify : ils ne sont pas dans ta bibliothèque tant que tu ne les y ajoutes pas (bouton *Ajouter à la bibliothèque* sur leur page). La copie ajoutée t'appartient et n'est plus synchronisée. En arrière-plan, Spool prépare tout de même les premiers titres de chaque classement pour qu'ils démarrent sans attente (`SPOOL_AUTOCHARTS`, `0` pour désactiver).

## Stack

**Go + SQLite + Svelte 5.** Un seul binaire (l'interface compilée y est embarquée), pas de CGO. Node n'est nécessaire que pour *construire*
l'interface, jamais pour la faire tourner. Côté Go : `modernc.org/sqlite`, `x/text`, `x/time`.

```
main.go                  assemblage, arrêt propre
internal/match           identité d'un morceau + scoring des sources  ← le cerveau anti-doublon / anti-clip
internal/catalog         Deezer (métadonnées, similaires), charts Apple/Deezer, Last.fm
internal/resolver        yt-dlp : recherche multi-requêtes, choix, téléchargement
internal/downloader      file prioritaire, tags ffmpeg, pochettes, rangement
internal/reco            recommandations (5 sources pondérées)
internal/library         logique métier (résoudre une référence, sauver une playlist)
internal/autopilot       rafraîchit les charts toutes les 6 h
internal/server          API JSON + streaming Range + SSE
web/                     interface Svelte : src/lib (état, API, routeur), src/components, src/pages
```

## Comment ça marche

**Ne pas télécharger deux fois** : chaque morceau a une identité normalisée (`artiste|titre` sans accents, sans « feat. », « Remastered »…,
mais « Live » et « Remix » restent distincts), recoupée avec l'ISRC et l'id Deezer. Deux sources qui mènent à la même vidéo partagent le même fichier.

**Ne pas télécharger le mauvais morceau** : le catalogue (Deezer) dit ce qu'on cherche (titre, artiste, **durée**).
Chaque résultat YouTube/SoundCloud est noté : durée identique (+40), chaîne « Topic » (+30), mots du titre, artiste ;
pénalités pour clip, live, remix, cover, slowed, karaoke, mix… (sauf si le titre voulu les contient).
Sous le seuil (50), Spool **échoue** plutôt que de se tromper, et propose « Réessayer » ou une URL manuelle
(`POST /api/tracks/{ref}/source`). Les règles sont testées : `go test ./internal/match`.

**Zéro attente** : priorités `0` lecture demandée · `1` morceau suivant · `2` playlists · `3` charts en tâche de fond.
À chaque lecture, Spool calcule les suites probables et télécharge les 2 premières. En fin de file, la radio ∞ enchaîne
des recommandations, déjà prêtes.

**Recommandations** (`internal/reco`), poids cumulés, donc le consensus gagne :
tes habitudes (ce que tu enchaînes après ce titre) 1.5 · Last.fm 1.2 · radio Deezer de l'artiste 1.0 ·
tops des artistes proches 0.8 · même artiste 0.5 ; bonus de BPM proche ; max 2 titres par artiste ;
exclusion de ce que tu viens d'écouter. Chaque proposition affiche **pourquoi**. Les candidats peuvent être absents de la bibliothèque.

## API (extraits)

`POST /api/auth/login|logout|setup` · `GET /api/auth/me` · `/api/admin/health|library|users` (admin) · `GET /api/artists/{id}` · `GET /api/albums/{id}` ·
`GET /api/home` · `GET /api/search?q=` · `GET /api/charts` · `GET /api/chart?id=` · `POST /api/tracks/{ref}/play` ·
`GET /api/tracks/{ref}/next` · `GET /api/stream/{id}` (Range) · `GET /api/events` (SSE) · `/api/playlists…`

`{ref}` = id local (`42`) ou morceau du catalogue pas encore en base (`dz:3135556`).

## Politesse envers les services externes

| Service | Limite appliquée par Spool | Protection en plus |
|---|---|---|
| Deezer | 8 requêtes/s (rafale de 4) ; leur limite : 50 par 5 s | réponses gardées 3 min, appels identiques fusionnés, pause de 5 s puis un nouvel essai si le quota est dépassé |
| Last.fm | 3 requêtes/s (rafale de 2) ; leur limite : ~5/s | – |
| YouTube / SoundCloud (yt-dlp) | 1 commande toutes les 0,8 s (rafale de 3) + 2 téléchargements en parallèle | – |
| LRCLIB (paroles) | 3 requêtes/s (rafale de 3) | résultat gardé en base ; un titre sans paroles n'est recherché qu'une fois par semaine |
| Apple Music (classements) | 1 requête par classement toutes les 3 h | un seul chargement à la fois, pause de 2 min après un échec |

Côté interface, l'accueil reste en mémoire : il n'est redemandé (en silence) qu'au bout de 5 minutes, ou 30 s après avoir écouté quelque chose.

## Limites actuelles

- Les comptes protègent l'accès, mais Spool n'est pas pensé pour être exposé tel quel sur Internet : utilise un reverse proxy HTTPS.
- **Usage légal** : Spool télécharge depuis des plateformes tierces avec yt-dlp. Respecte leurs conditions d'utilisation et la législation de ton pays. Il est prévu pour un usage personnel, avec de la musique que tu as le droit de copier.
- Le premier morceau d'un artiste inconnu attend son téléchargement (5–20 s) ; ensuite la suite est prête.
- Pas de Shazam : aucune API publique officielle. Remplacé par Apple Music + Deezer (voir la roadmap).

## Feuille de route

Voir [ROADMAP.md](ROADMAP.md) : paroles, BPM, crossfade, clips, Google Cast, app Google TV…

## Licence

[MIT](LICENSE)
