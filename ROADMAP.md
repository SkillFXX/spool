# Roadmap

Ordonnée par rapport valeur / effort. Les points d'extension existent déjà dans le code.

## Court terme (le socle devient agréable)
- [ ] **Lecture pendant le téléchargement** : servir le fichier partiel dès les premiers Mo (yt-dlp `--downloader ffmpeg` vers un flux) pour supprimer les 5–20 s du premier titre.
- [ ] **Sélection manuelle de la source** dans l'UI : afficher les 5 meilleurs candidats avec leur score (`resolver.Find` les a déjà) et laisser choisir.
- [ ] **Vérification post-téléchargement** : comparer la durée réelle (ffprobe) à celle du catalogue, retélécharger le candidat suivant si écart > 8 s.
- [ ] **Normalisation du volume** (ReplayGain via `ffmpeg loudnorm`, tag uniquement) pour éviter les écarts de niveau entre titres.
- [x] **Authentification** et comptes multiples (historique, likes et recos par utilisateur) : fait.
- [ ] Nettoyage automatique : supprimer les titres jamais écoutés ni likés au-delà d'un quota de disque.

## Découverte (la partie la plus créative)
- [ ] **Mix « Découverte hebdo »** : artistes proches de tes favoris que tu n'as *jamais* écoutés.
- [ ] **Radios par humeur / activité** via les tags Last.fm (`tag.getTopTracks`) et les genres Deezer.
- [ ] **Nouveautés des artistes que tu écoutes** : Deezer `/artist/{id}/albums` + MusicBrainz, téléchargées dès la sortie.
- [ ] **Transitions harmoniques** : filtrer les recos par BPM et tonalité compatibles (roue de Camelot) quand disponibles.
- [ ] **ListenBrainz** : recommandations collaboratives ouvertes, une fois un compte lié, et scrobbling sortant.
- [ ] **Charts supplémentaires** : Billboard, Spotify Charts (pages publiques), Shazam Top via Apple, charts par genre Deezer.
- [ ] **« Ça ressemble à ce que j'écoutais le soir »** : signaux d'horaire dans l'historique.

## Évolutions annoncées
- [ ] **Paroles** : LRCLIB (API ouverte, paroles synchronisées) ; stockage `.lrc` à côté du fichier.
- [ ] **BPM / tonalité** : Deezer fournit un BPM partiel ; compléter par analyse locale (`aubio` / `essentia`) en tâche de fond.
- [ ] **Mix entre morceaux (crossfade, DJ)** : crossfade côté client dès maintenant (Web Audio, deux `<audio>`), puis calage au BPM avec les points d'entrée/sortie.
- [ ] **Clips** : télécharger la vidéo à la demande depuis la même source (le résolveur la connaît déjà), mode « clip » dans le lecteur.
- [ ] **Google Cast** : le serveur sert déjà du m4a avec Range ; ajouter un récepteur Cast par défaut + bouton Cast (Cast SDK web ou `go-chromecast` côté serveur).
- [ ] **App Google TV / Android TV** : client Compose TV sur la même API JSON (aucune modification serveur) ; ou PWA plein écran.
- [ ] **PWA installable** + MediaSession (déjà branchée) pour le contrôle depuis l'écran verrouillé.
- [ ] **Import** de playlists Spotify / Deezer / YouTube par lien (les titres passent par `library.Ensure`).

## Robustesse
- [ ] Mise à jour automatique de yt-dlp en cas d'échecs en série (la cause n°1 de panne).
- [x] Cookies YouTube optionnels (`SPOOL_COOKIES_FILE`, `SPOOL_COOKIES_FROM`) : fait.
- [ ] Tests d'intégration du downloader avec un faux `yt-dlp` (script).
- [ ] Métriques (`/metrics`) : temps de résolution, taux d'échec, taille de file.
