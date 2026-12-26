// État partagé de l'application : lecture, file d'attente, likes, bibliothèque, statuts de téléchargement.
// Les objets exportés sont réactifs : les composants qui les lisent se mettent à jour tout seuls.
import { api } from './api.js';

export const app = $state({
  queue: [], idx: -1, current: null,
  pending: null, // morceau demandé mais pas encore prêt : l'ancien continue de jouer en attendant
  shuffle: false, repeat: 'off', // repeat : off | all | one
  lyricsOpen: false, // vue plein écran des paroles
  radio: false, // la suite de la file est générée (titres similaires) et se renouvelle à chaque titre
  playlists: [], likedCount: 0,
  nowOpen: false, message: '',
  rev: 0, // incrémenté quand le contenu d'une playlist change : les pages se rechargent
});
export const player = $state({ time: 0, dur: 0, paused: true, volume: 0.8 });

// Par id de morceau, mis à jour en direct par le serveur (SSE) ou par les actions de l'utilisateur.
export const statuses = $state({});
export const errors = $state({});
export const liked = $state({});

export const audio = new Audio();
audio.volume = 0.8;

export const statusOf = (t) => statuses[t.id] ?? t.status ?? 'missing';
export const errorOf = (t) => errors[t.id] ?? t.error ?? '';
export const isLiked = (t) => liked[t.id] ?? !!t.liked;
const same = (a, b) => !!a && !!b && (a.id && b.id ? a.id === b.id : a.ref === b.ref);
export const isCurrent = (t) => same(app.current, t);
export const isPending = (t) => same(app.pending, t);

// ---------- accueil : gardé en mémoire ----------
// Revenir sur l'accueil réaffiche tout de suite ce qu'on avait, sans loader. Il n'est redemandé au serveur
// (en silence, sans rien effacer) que s'il date de plus de 5 minutes, ou de plus de 30 s après avoir écouté
// quelque chose (« Reprendre » et les suggestions ont changé).
export const home = $state({ sections: [], charts: [], at: 0, dirty: false, loading: false });

export async function loadHome() {
  if (home.loading) return;
  const age = Date.now() - home.at;
  if (home.at && age < (home.dirty ? 30_000 : 300_000)) return;
  home.loading = true;
  // Les classements arrivent vite : on les affiche sans attendre les recommandations, plus longues à calculer.
  api('/charts').then((c) => (home.charts = c)).catch(() => {});
  try {
    home.sections = (await api('/home')).filter((s) => s.tracks.length);
    home.at = Date.now();
    home.dirty = false;
  } catch { /* on garde l'ancien affichage */ }
  home.loading = false;
}

// ---------- notifications ----------
let toastTimer;
export function toast(msg) {
  app.message = msg;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => (app.message = ''), 2800);
}

// ---------- téléchargements : événements du serveur ----------
let waiting = null; // { id, resolve, reject } : le morceau qu'on attend pour le jouer

let events = null;
export function startEvents() {
  stopEvents();
  events = new EventSource('/api/events');
  events.onmessage = (m) => {
    const e = JSON.parse(m.data);
    statuses[e.id] = e.status;
    if (e.error) errors[e.id] = e.error; else delete errors[e.id];
    if (waiting?.id === e.id) {
      if (e.status === 'ready') waiting.resolve();
      if (e.status === 'failed') waiting.reject(new Error(e.error || 'échec'));
    }
  };
}
export function stopEvents() { events?.close(); events = null; }

// Remet tout à zéro (déconnexion, changement de compte) : rien de l'ancien compte ne doit rester.
export function resetState() {
  storeKey = null; // plus d'écriture : la lecture de ce compte est déjà sauvegardée
  stopEvents();
  playToken++;
  audio.pause(); audio.removeAttribute('src'); audio.load();
  Object.assign(app, { queue: [], idx: -1, current: null, pending: null, radio: false, lyricsOpen: false, playlists: [], likedCount: 0, nowOpen: false, message: '', rev: 0 });
  Object.assign(player, { time: 0, dur: 0, paused: true });
  Object.assign(home, { sections: [], charts: [], at: 0, dirty: false, loading: false });
  resumeAt = 0; restoring = false;
  for (const o of [statuses, errors, liked]) for (const k of Object.keys(o)) delete o[k];
  firstPlay = true;
}

// ---------- analyse du son (visualiseur) ----------
let actx = null, analyser = null, freq = null, analyserFailed = false;
function ensureAnalyser() {
  if (analyserFailed) return;
  if (actx) { if (actx.state === 'suspended') actx.resume(); return; }
  try {
    const ctx = new (window.AudioContext || window.webkitAudioContext)();
    const an = ctx.createAnalyser();
    an.fftSize = 512; an.smoothingTimeConstant = 0.6;
    ctx.createMediaElementSource(audio).connect(an);
    an.connect(ctx.destination);
    actx = ctx; analyser = an; freq = new Uint8Array(an.frequencyBinCount);
    if (ctx.state === 'suspended') ctx.resume();
  } catch { analyserFailed = true; }
}

// Remplit out[0..2] (0 à 1) avec l'énergie des graves, médiums et aigus. false si l'analyse est indisponible.
// Chaque bande est réglée sur sa propre dynamique (gain automatique) : les graves, naturellement bien plus forts,
// ne saturent plus, et les aigus, plus faibles, restent visibles.
const BANDS = [[1, 4], [4, 24], [24, 110]]; // bins de 94 Hz (fftSize 512) : ~100-375 Hz, 375 Hz-2,3 kHz, 2,3-10 kHz
const lo = [255, 255, 255], hi = [1, 1, 1];
export function levels(out) {
  if (!analyser) return false;
  analyser.getByteFrequencyData(freq);
  BANDS.forEach(([a, b], k) => {
    let sum = 0;
    for (let i = a; i < b; i++) sum += freq[i];
    const v = sum / (b - a);
    hi[k] = Math.max(v, hi[k] * 0.995 + v * 0.005 - 0.05); // plafond récent, qui redescend lentement
    lo[k] = Math.min(v, lo[k] + (hi[k] - lo[k]) * 0.004);   // plancher récent, qui remonte lentement
    const range = Math.max(hi[k] - lo[k], 24);              // évite d'amplifier le bruit dans le silence
    out[k] = Math.pow(Math.min(1, Math.max(0, (v - lo[k]) / range)), 1.4);
  });
  return true;
}

// ---------- reprise après rafraîchissement ----------
// La file, le titre, la position, le volume et les modes sont gardés dans le navigateur (un espace par compte).
// Le navigateur interdit de relancer le son tout seul : la lecture revient en pause, au bon endroit.
let storeKey = null, resumeAt = 0, restoring = false;
const slim = (t) => ({ id: t.id, ref: t.ref, title: t.title, artist: t.artist, artistId: t.artistId, album: t.album, year: t.year, duration: t.duration, bpm: t.bpm, cover: t.cover, reason: t.reason, liked: isLiked(t) });

function persist() {
  if (!storeKey || !app.current) return;
  lastSave = Date.now();
  let q = app.queue, idx = app.idx;
  if (q.length > 200) { const from = Math.max(0, idx - 20); q = q.slice(from, from + 200); idx -= from; }
  try {
    localStorage.setItem(storeKey, JSON.stringify({
      queue: q.map(slim), idx, time: audio.currentTime || resumeAt || 0,
      shuffle: app.shuffle, repeat: app.repeat, volume: player.volume, nowOpen: app.nowOpen, radio: app.radio,
    }));
  } catch { /* stockage plein ou interdit : tant pis, ce n'est qu'un confort */ }
}
addEventListener('pagehide', persist);

export function restorePlayer(uid) {
  storeKey = 'spool:player:' + uid;
  let s;
  try { s = JSON.parse(localStorage.getItem(storeKey)); } catch { return; }
  if (!s?.queue?.length || !(s.idx >= 0 && s.idx < s.queue.length)) return;
  app.queue = s.queue; app.idx = s.idx; app.current = s.queue[s.idx];
  app.shuffle = !!s.shuffle; app.nowOpen = !!s.nowOpen; app.radio = !!s.radio;
  app.repeat = ['off', 'all', 'one'].includes(s.repeat) ? s.repeat : 'off';
  audio.loop = app.repeat === 'one';
  if (typeof s.volume === 'number') { player.volume = s.volume; audio.volume = s.volume; }
  resumeAt = s.time || 0;
  player.time = resumeAt; player.dur = app.current.duration || 0;
  setMediaSession(app.current);
  if (app.current.id) {
    restoring = true;
    audio.preload = 'metadata';
    audio.addEventListener('loadedmetadata', () => { if (resumeAt) audio.currentTime = resumeAt; resumeAt = 0; restoring = false; }, { once: true });
    audio.src = `/api/stream/${app.current.id}`;
  }
}

// ---------- lecture ----------
let firstPlay = true;
let playToken = 0; // identifie la dernière demande de lecture : les plus anciennes sont abandonnées

export async function playIndex(i, at = 0) {
  const q = app.queue;
  if (i < 0 || i >= q.length) return;
  ensureAnalyser(); // ici, on est encore dans le clic de l'utilisateur : le navigateur autorise le son
  const token = ++playToken;
  const prevId = app.current?.id || 0;
  const t = q[i];
  // Rien ne joue encore : on affiche tout de suite le titre. Sinon l'ancien continue, et le nouveau est « en attente ».
  app.pending = t;
  if (!app.current) { app.current = t; app.idx = i; }

  let played;
  try {
    played = await api(`/tracks/${encodeURIComponent(t.ref)}/play`, { method: 'POST', body: { prev: prevId } });
  } catch (e) {
    if (token === playToken) app.pending = null;
    return toast('Erreur : ' + e.message);
  }
  // Le serveur renvoie l'identité locale du morceau (une référence "dz:123" devient un id local).
  Object.assign(t, { id: played.id, ref: played.ref, status: played.status, error: played.error, album: played.album, year: played.year, bpm: played.bpm });
  statuses[t.id] = played.status;
  if (token !== playToken) return;

  if (played.status !== 'ready') {
    // Pas encore là : il est en tête de la file de téléchargement, on attend son événement "ready".
    try {
      await new Promise((resolve, reject) => (waiting = { id: t.id, resolve, reject }));
    } catch (e) {
      if (token === playToken) { app.pending = null; toast(`« ${t.title} » : ${e.message}`); }
      return;
    }
    if (token !== playToken) return; // l'utilisateur a changé de morceau entre-temps
  }
  // C'est prêt : on bascule d'un coup (pochette, titre et son en même temps).
  app.current = t; app.idx = i; app.pending = null;
  audio.src = `/api/stream/${t.id}`;
  restoring = false; resumeAt = 0;
  home.dirty = true;
  if (at) audio.addEventListener('loadedmetadata', () => (audio.currentTime = at), { once: true });
  audio.play().catch(() => {});
  setMediaSession(t);
  persist();
  if (firstPlay) { firstPlay = false; app.nowOpen = true; }
  // Prépare la suite pour qu'il n'y ait aucune attente : les 2 prochains de la file.
  if (app.radio) refreshUpcoming(t);
  else prefetchNext(i);
}

function prefetchNext(i) {
  app.queue.slice(i + 1, i + 3).forEach((n) => api(`/tracks/${encodeURIComponent(n.ref)}/prefetch`, { method: 'POST' }).catch(() => {}));
}

// Une playlist, un album : la file est exactement cette liste.
export function playList(list, i = 0) {
  app.radio = false;
  app.queue = [...list];
  playIndex(i);
}

// Un titre choisi seul (résultat de recherche) : la suite, ce sont des titres similaires, pas le reste des résultats.
export function playRadio(t) {
  app.radio = true;
  app.queue = [t];
  playIndex(0);
}

// Mode radio : à chaque nouveau titre, les suggestions à venir sont recalculées à partir de lui.
// Ce que l'utilisateur a ajouté lui-même à la file (sans « reason ») est conservé, devant.
let refreshToken = 0;
async function refreshUpcoming(t) {
  const token = ++refreshToken;
  let recs;
  try { recs = await api(`/tracks/${encodeURIComponent(t.ref)}/next?n=8`); } catch { return; }
  if (token !== refreshToken || app.current !== t) return;
  const at = app.queue.indexOf(t);
  if (at < 0) return;
  const kept = app.queue.slice(at + 1).filter((x) => !x.reason);
  const have = new Set([...app.queue.slice(0, at + 1), ...kept].map((x) => x.ref));
  const fresh = recs.filter((r) => !have.has(r.ref));
  app.queue = [...app.queue.slice(0, at + 1), ...kept, ...fresh];
  prefetchNext(at);
}

// Position « de référence » : le titre demandé s'il y en a un en attente (clics rapides sur Suivant).
const here = () => (app.pending ? app.queue.indexOf(app.pending) : app.idx);

export async function next(auto = false) {
  const q = app.queue;
  const at = here();
  if (app.shuffle && q.length > 1) {
    let j;
    do { j = Math.floor(Math.random() * q.length); } while (j === at);
    return playIndex(j);
  }
  if (at + 1 < q.length) return playIndex(at + 1);
  if (app.repeat === 'all') return playIndex(0);
  if (!app.current) return;
  // Fin de la file : lecture automatique de recommandations, comme Spotify.
  try {
    const recs = await api(`/tracks/${encodeURIComponent(app.current.ref)}/next?n=8`);
    app.radio = true;
    app.queue.push(...recs);
    playIndex(at + 1);
  } catch {
    if (!auto) toast('Plus de recommandations pour ce titre');
  }
}

export function prev() {
  if (audio.currentTime > 3) audio.currentTime = 0;
  else playIndex(here() - 1);
}

export function togglePlay() {
  if (audio.src) return audio.paused ? audio.play() : audio.pause();
  // Lecture restaurée après un rafraîchissement mais pas encore chargée : on la relance là où elle en était.
  if (app.current) playIndex(app.idx, resumeAt);
}
export const seek = (fraction) => { if (audio.duration) audio.currentTime = fraction * audio.duration; };
export function setVolume(v) { audio.volume = v; player.volume = v; persist(); }
export function toggleShuffle() { app.shuffle = !app.shuffle; persist(); }
export function cycleRepeat() {
  app.repeat = { off: 'all', all: 'one', one: 'off' }[app.repeat];
  audio.loop = app.repeat === 'one'; // le navigateur rejoue le titre sans coupure
  persist();
}

audio.onplay = () => (player.paused = false);
audio.onpause = () => { player.paused = true; persist(); };
audio.onended = () => next(true);
audio.onerror = () => {
  if (restoring) { // titre restauré mais plus lisible (pas téléchargé, supprimé) : on attend que l'utilisateur lance la lecture
    restoring = false; audio.removeAttribute('src'); audio.load(); return;
  }
  if (app.current && audio.src) toast('Lecture impossible pour ce titre');
};

let preparing = false;
let lastSave = 0;
audio.ontimeupdate = () => {
  player.time = audio.currentTime;
  player.dur = audio.duration || 0;
  if (Date.now() - lastSave > 2000) persist();
  // 30 s avant la fin, si la file est vide, on prépare déjà la recommandation suivante.
  // (pas en mode répétition : la file doit rester celle de l'utilisateur pour pouvoir boucler)
  if (app.repeat === 'off' && player.dur && player.dur - player.time < 30 && app.idx + 1 >= app.queue.length && !preparing && app.current) {
    preparing = true;
    api(`/tracks/${encodeURIComponent(app.current.ref)}/next?n=6`)
      .then((r) => app.queue.push(...r)).catch(() => {}).finally(() => (preparing = false));
  }
};

function setMediaSession(t) {
  if (!('mediaSession' in navigator)) return;
  navigator.mediaSession.metadata = new MediaMetadata({ title: t.title, artist: t.artist, album: t.album || '', artwork: t.cover ? [{ src: t.cover }] : [] });
  navigator.mediaSession.setActionHandler('nexttrack', () => next());
  navigator.mediaSession.setActionHandler('previoustrack', prev);
}

// ---------- j'aime ----------
export async function toggleLike(t) {
  try {
    const u = await api(`/tracks/${encodeURIComponent(t.ref)}/like`, { method: isLiked(t) ? 'DELETE' : 'POST' });
    Object.assign(t, { id: u.id, ref: u.ref });
    liked[u.id] = !!u.liked;
    toast(u.liked ? 'Ajouté aux titres likés' : 'Retiré des titres likés');
    loadLibrary();
  } catch (e) { toast(e.message); }
}

// ---------- bibliothèque et playlists ----------
export async function loadLibrary() {
  const [pls, likedTracks] = await Promise.all([api('/playlists').catch(() => []), api('/liked').catch(() => [])]);
  app.playlists = pls;
  app.likedCount = likedTracks.length;
}

export const nextPlaylistName = () => `Ma playlist n° ${app.playlists.filter((p) => p.kind === 'user').length + 1}`;

export async function createPlaylist() {
  const r = await api('/playlists', { method: 'POST', body: { name: nextPlaylistName() } });
  await loadLibrary();
  return r.id;
}

// pl = null : crée une nouvelle playlist
export async function addToPlaylist(t, pl) {
  try {
    const target = pl ?? { id: await createPlaylist(), name: 'nouvelle playlist' };
    await api(`/playlists/${target.id}/tracks`, { method: 'POST', body: { ref: t.ref } });
    toast(`Ajouté à « ${target.name} »`);
    await loadLibrary();
    app.rev++;
  } catch (e) { toast(e.message); }
}

// Télécharger un titre à la demande (badge « Télécharger »), sans le lancer.
export async function downloadTrack(t) {
  try {
    const u = await api(`/tracks/${encodeURIComponent(t.ref)}/prefetch`, { method: 'POST' });
    Object.assign(t, { id: u.id, ref: u.ref });
    statuses[u.id] = u.status;
  } catch (e) { toast(e.message); }
}

export async function retryDownload(t) {
  await api(`/tracks/${t.ref}/retry`, { method: 'POST' });
  toast('Nouvelle tentative…');
}
