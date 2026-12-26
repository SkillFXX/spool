// Menu contextuel (clic droit ou bouton ⋯). Le composant ContextMenu l'affiche.
import { app, isLiked, statusOf, toggleLike, addToPlaylist, retryDownload } from './state.svelte.js';
import { go } from './router.svelte.js';

export const menu = $state({ open: false, x: 0, y: 0, items: [] });

export function openMenu(e, items) {
  e.preventDefault();
  e.stopPropagation();
  Object.assign(menu, { open: true, x: e.clientX, y: e.clientY, items: items.filter(Boolean) });
}
export const closeMenu = () => (menu.open = false);

// ctx : { playlistId, onRemove } quand le morceau est affiché dans une playlist
export function openTrackMenu(e, t, ctx = {}) {
  openMenu(e, [
    { head: 'Ajouter à la playlist' },
    { label: '＋ Nouvelle playlist', fn: () => addToPlaylist(t, null) },
    ...app.playlists.filter((p) => p.kind === 'user' && p.id !== ctx.playlistId).map((p) => ({ label: p.name, fn: () => addToPlaylist(t, p) })),
    { sep: true },
    t.artistId && { label: 'Aller à l\'artiste', fn: () => go('#/artist/' + t.artistId) },
    { label: isLiked(t) ? 'Retirer des titres likés' : 'Ajouter aux titres likés', fn: () => toggleLike(t) },
    ctx.onRemove && { label: 'Retirer de cette playlist', fn: () => ctx.onRemove(t) },
    statusOf(t) === 'failed' && { label: 'Réessayer le téléchargement', fn: () => retryDownload(t) },
  ]);
}
