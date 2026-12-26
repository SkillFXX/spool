// Appels à l'API Spool et petits utilitaires d'affichage.

// Appelé quand le serveur répond 401 (session expirée) : l'application revient à l'écran de connexion.
let onUnauthorized = null;
export const setUnauthorizedHandler = (fn) => (onUnauthorized = fn);

export async function api(path, { method = 'GET', body, signal } = {}) {
  const res = await fetch('/api' + path, {
    method, signal,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith('/auth/')) onUnauthorized?.();
    throw new Error(((await res.text()) || res.statusText).trim());
  }
  return res.status === 204 ? null : res.json();
}

export const fmt = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
export const plural = (n, one, many) => `${n} ${n > 1 ? many : one}`;
export const hash = (s) => [...s].reduce((h, c) => (h * 31 + c.charCodeAt(0)) >>> 0, 7);

// Couleur de fond d'une page, dérivée de son nom (stable d'une visite à l'autre).
export const tint = (name) => `hsl(${hash(name) % 360} 38% 26%)`;

// Dégradé d'une pochette générée (quand il n'y a pas d'image).
export function gradient(name) {
  const h = hash(name || '?') % 360;
  return `--c1:hsl(${h} 55% 38%);--c2:hsl(${(h + 40) % 360} 55% 58%)`;
}

// "Deezer — Top FR" → "Top FR" ; "Apple Music — Top FR" → "Top FR · Apple Music" (évite les doublons de nom)
export const shortName = (n) => (n.startsWith('Apple Music — ') ? n.slice(14) + ' · Apple Music' : n.replace(/^Deezer — /, ''));

export function bytes(n) {
  if (n == null || n < 0) return '—';
  const units = ['o', 'Ko', 'Mo', 'Go', 'To'];
  let i = 0;
  while (n >= 1024 && i < units.length - 1) { n /= 1024; i++; }
  return `${i ? n.toFixed(n < 10 ? 1 : 0) : n} ${units[i]}`;
}
export const dateFr = (unix) => (unix ? new Date(unix * 1000).toLocaleDateString('fr-FR') : '—');
