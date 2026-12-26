// Compte connecté. `ready` passe à true une fois qu'on sait si une session existe.
import { api, setUnauthorizedHandler } from './api.js';
import { resetState } from './state.svelte.js';

export const auth = $state({ ready: false, user: null, needsSetup: false });

setUnauthorizedHandler(() => { if (auth.user) { resetState(); auth.user = null; } });

export async function refreshAuth() {
  try {
    const r = await api('/auth/me');
    auth.user = r.user;
    auth.needsSetup = r.needsSetup;
  } catch { auth.user = null; }
  auth.ready = true;
}

async function enter(path, username, password) {
  resetState();
  const r = await api(path, { method: 'POST', body: { username, password } });
  auth.needsSetup = false;
  auth.user = r.user;
}
export const login = (u, p) => enter('/auth/login', u, p);
export const setup = (u, p) => enter('/auth/setup', u, p);

export async function logout() {
  await api('/auth/logout', { method: 'POST' }).catch(() => {});
  resetState();
  auth.user = null;
}
