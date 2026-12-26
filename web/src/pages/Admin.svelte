<!-- Administration : état des services, musique téléchargée et place prise, comptes. -->
<script>
  import Page from '../components/Page.svelte';
  import Loader from '../components/Loader.svelte';
  import Icon from '../components/Icon.svelte';
  import { auth } from '../lib/auth.svelte.js';
  import { api, bytes, dateFr, plural } from '../lib/api.js';
  import { toast, retryDownload } from '../lib/state.svelte.js';

  let tab = $state('services');

  // ---- services ----
  let checks = $state(null);
  let checking = $state(false);
  async function runChecks() {
    checking = true;
    try { checks = await api('/admin/health'); } catch (e) { toast(e.message); }
    checking = false;
  }
  const groups = $derived.by(() => {
    const g = {};
    for (const c of checks || []) (g[c.group] ||= []).push(c);
    return Object.entries(g);
  });
  const counts = $derived({
    error: (checks || []).filter((c) => c.status === 'error').length,
    warn: (checks || []).filter((c) => c.status === 'warn').length,
  });

  // ---- bibliothèque ----
  let lib = $state(null);
  let filter = $state('');
  let limit = $state(100);
  let order = $state('artist'); // artist | size | added
  async function loadLib() {
    try { lib = await api('/admin/library'); } catch (e) { toast(e.message); }
  }
  const rows = $derived.by(() => {
    const q = filter.trim().toLowerCase();
    let r = (lib?.tracks || []).filter((t) => !q || `${t.artist} ${t.title} ${t.album}`.toLowerCase().includes(q));
    if (order === 'size') r = [...r].sort((a, b) => b.size - a.size);
    if (order === 'added') r = [...r].sort((a, b) => b.addedAt - a.addedAt);
    return r;
  });
  async function removeFile(t) {
    if (!confirm(`Supprimer le fichier de « ${t.artist} - ${t.title} » (${bytes(t.size)}) ?\nLe titre restera connu et pourra être retéléchargé s'il est relancé.`)) return;
    try { await api('/admin/tracks/' + t.id, { method: 'DELETE' }); toast('Fichier supprimé'); loadLib(); } catch (e) { toast(e.message); }
  }

  // ---- nettoyage automatique du disque ----
  let gc = $state(null);       // { settings, preview, last }
  let gcForm = $state({ enabled: false, gb: 20, keepLiked: true, keepPlaylists: true });
  let gcBusy = $state(false);
  async function loadGC() {
    try {
      gc = await api('/admin/gc');
      const s = gc.settings;
      gcForm = { enabled: s.enabled, gb: s.maxBytes ? Math.round((s.maxBytes / 2 ** 30) * 10) / 10 : 20, keepLiked: s.keepLiked, keepPlaylists: s.keepPlaylists };
    } catch (e) { toast(e.message); }
  }
  async function saveGC() {
    gcBusy = true;
    try {
      gc = await api('/admin/gc', { method: 'PUT', body: { enabled: gcForm.enabled, maxBytes: Math.round(gcForm.gb * 2 ** 30), keepLiked: gcForm.keepLiked, keepPlaylists: gcForm.keepPlaylists } });
      toast(gcForm.enabled ? 'Nettoyage automatique activé' : 'Réglages enregistrés');
      loadLib();
    } catch (e) { toast(e.message); }
    gcBusy = false;
  }
  async function runGC() {
    const p = gc?.preview;
    if (!confirm(`Supprimer maintenant ${plural(p.removed, 'fichier', 'fichiers')} (${bytes(p.freed)}) ?\nIls restent connus et se retéléchargent s'ils sont relancés.`)) return;
    gcBusy = true;
    try { const r = await api('/admin/gc/run', { method: 'POST' }); toast(`${plural(r.removed, 'fichier supprimé', 'fichiers supprimés')} · ${bytes(r.freed)} libérés`); await loadGC(); loadLib(); } catch (e) { toast(e.message); }
    gcBusy = false;
  }

  // ---- utilisateurs ----
  let users = $state(null);
  let nu = $state({ username: '', password: '', role: 'user' });
  let formError = $state('');
  async function loadUsers() {
    try { users = await api('/admin/users'); } catch (e) { toast(e.message); }
  }
  async function createUser(e) {
    e.preventDefault();
    formError = '';
    try {
      await api('/admin/users', { method: 'POST', body: nu });
      toast(`Compte « ${nu.username} » créé`);
      nu = { username: '', password: '', role: 'user' };
      loadUsers();
    } catch (err) { formError = err.message; }
  }
  async function setRole(u) {
    const role = u.role === 'admin' ? 'user' : 'admin';
    try { await api('/admin/users/' + u.id, { method: 'PATCH', body: { role } }); loadUsers(); } catch (e) { toast(e.message); }
  }
  async function resetPassword(u) {
    const password = prompt(`Nouveau mot de passe pour « ${u.username} » (8 caractères minimum).\nIl sera déconnecté de tous ses appareils.`);
    if (!password) return;
    try { await api('/admin/users/' + u.id, { method: 'PATCH', body: { password } }); toast('Mot de passe modifié'); } catch (e) { toast(e.message); }
  }
  async function removeUser(u) {
    if (!confirm(`Supprimer le compte « ${u.username} » ?\nSes playlists, ses likes et son historique seront supprimés définitivement. La musique téléchargée est conservée.`)) return;
    try { await api('/admin/users/' + u.id, { method: 'DELETE' }); toast('Compte supprimé'); loadUsers(); } catch (e) { toast(e.message); }
  }

  // Charge chaque onglet à sa première ouverture.
  $effect(() => {
    if (tab === 'services' && !checks && !checking) runChecks();
    if (tab === 'library' && !lib) { loadLib(); loadGC(); }
    if (tab === 'users' && !users) loadUsers();
  });
</script>

<Page name="admin">
  {#if auth.user.role !== 'admin'}
    <div class="msg">Cette page est réservée à l'administrateur.</div>
  {:else}
    <h1>Administration</h1>
    <div class="tabs" role="tablist">
      <button role="tab" aria-selected={tab === 'services'} class={[tab === 'services' && "on"]} onclick={() => (tab = 'services')}>Services</button>
      <button role="tab" aria-selected={tab === 'library'} class={[tab === 'library' && "on"]} onclick={() => (tab = 'library')}>Bibliothèque</button>
      <button role="tab" aria-selected={tab === 'users'} class={[tab === 'users' && "on"]} onclick={() => (tab = 'users')}>Utilisateurs</button>
    </div>

    {#if tab === 'services'}
      <div class="bar">
        {#if checks}
          <span class={["sum", counts.error ? "bad" : counts.warn ? "mid" : "good"]}>
            {counts.error ? plural(counts.error, 'service en panne', 'services en panne') : counts.warn ? plural(counts.warn, 'avertissement', 'avertissements') : 'Tout fonctionne'}
          </span>
        {/if}
        <button class="btn" onclick={runChecks} disabled={checking}><Icon name="refresh" size={16} />Vérifier maintenant</button>
      </div>
      {#if !checks}<Loader label="Vérification des services…" />
      {:else}
        {#each groups as [name, list]}
          <h3>{name}</h3>
          <div class="table">
            {#each list as c}
              <div class="check">
                <span class={["dot", c.status]} title={c.status}></span>
                <div class="what"><b>{c.name}</b><span class="detail" title={c.detail}>{c.detail}</span></div>
                <span class="ms">{c.ms} ms</span>
              </div>
            {/each}
          </div>
        {/each}
      {/if}

    {:else if tab === 'library'}
      {#if !lib}<Loader label="Calcul de la place prise…" />
      {:else}
        <div class="stats">
          <div><b>{lib.count}</b><span>titres téléchargés</span></div>
          <div><b>{bytes(lib.bytes)}</b><span>de musique</span></div>
          <div><b>{bytes(lib.dataBytes)}</b><span>base et pochettes</span></div>
          <div><b>{lib.active}</b><span>téléchargements en cours</span></div>
        </div>
        <p class="path">Dossier : <code>{lib.musicDir}</code></p>

        <h3>Nettoyage automatique</h3>
        <div class="gc">
          <label class="sw"><input type="checkbox" bind:checked={gcForm.enabled} /> <span>Libérer de la place automatiquement</span></label>
          <p class="hint">Quand la musique dépasse la taille choisie, Spool supprime d'abord les titres <b>écoutés il y a le plus longtemps</b> (puis les moins écoutés), jusqu'à repasser à 90 % de la limite. Un titre supprimé reste connu : il se retélécharge s'il est relancé. Rien de ce qui a moins de 24 h n'est touché.</p>
          <div class="row">
            <label>Taille maximale <input class="num" type="number" min="0.1" step="0.5" bind:value={gcForm.gb} /> Go</label>
            <label class="sw"><input type="checkbox" bind:checked={gcForm.keepLiked} /> <span>Garder les titres likés</span></label>
            <label class="sw"><input type="checkbox" bind:checked={gcForm.keepPlaylists} /> <span>Garder les titres des playlists</span></label>
          </div>
          <div class="row">
            <button class="btn primary" disabled={gcBusy} onclick={saveGC}>Enregistrer</button>
            {#if gc?.settings.maxBytes}
              {#if gc.preview.removed > 0}
                <span class="hint">Maintenant : {bytes(gc.preview.before)} utilisés, {plural(gc.preview.removed, 'fichier serait supprimé', 'fichiers seraient supprimés')} ({bytes(gc.preview.freed)}).</span>
                <button class="btn small" disabled={gcBusy || !gc.settings.enabled} title={gc.settings.enabled ? '' : 'Active le nettoyage pour le lancer'} onclick={runGC}>Nettoyer maintenant</button>
              {:else}
                <span class="hint">Maintenant : {bytes(gc.preview.before)} utilisés, rien à supprimer.{gc.preview.before > gc.preview.target ? ' (Les titres restants sont protégés.)' : ''}</span>
              {/if}
            {/if}
          </div>
          {#if gc?.last?.removed}<p class="hint">Dernier nettoyage : {plural(gc.last.removed, 'fichier supprimé', 'fichiers supprimés')}, {bytes(gc.last.freed)} libérés, le {dateFr(gc.last.at)}.</p>{/if}
        </div>
        {#if lib.missing}<p class="warn">{plural(lib.missing, 'fichier est introuvable', 'fichiers sont introuvables')} sur le disque (supprimés à la main ?).</p>{/if}

        {#if lib.failed.length}
          <h3>Téléchargements en échec ({lib.failed.length})</h3>
          <div class="table">
            {#each lib.failed as f}
              <div class="check">
                <span class="dot error"></span>
                <div class="what"><b>{f.artist} - {f.title}</b><span class="detail">{f.error}</span></div>
                <button class="btn small" onclick={() => { retryDownload({ ref: String(f.id) }); loadLib(); }}>Réessayer</button>
              </div>
            {/each}
          </div>
        {/if}

        <h3>Musique téléchargée</h3>
        <div class="bar">
          <input class="filter" placeholder="Filtrer par titre, artiste, album…" bind:value={filter} oninput={() => (limit = 100)} />
          <select bind:value={order}><option value="artist">Par artiste</option><option value="size">Plus lourds d'abord</option><option value="added">Plus récents d'abord</option></select>
        </div>
        <div class="table">
          {#each rows.slice(0, limit) as t (t.id)}
            <div class="check">
              <div class="what"><b>{t.artist} - {t.title}</b><span class="detail">{t.path}</span></div>
              <span class="fmt">{t.format}</span>
              <span class="size">{t.size < 0 ? 'introuvable' : bytes(t.size)}</span>
              <span class="when">{dateFr(t.addedAt)}</span>
              <button class="icon" title="Supprimer le fichier" onclick={() => removeFile(t)}><Icon name="trash" size={18} /></button>
            </div>
          {:else}
            <div class="empty">Aucun titre.</div>
          {/each}
        </div>
        {#if rows.length > limit}<button class="btn more" onclick={() => (limit += 200)}>Afficher plus ({rows.length - limit} restants)</button>{/if}
      {/if}

    {:else}
      {#if !users}<Loader />
      {:else}
        <div class="table">
          {#each users as u (u.id)}
            <div class="check user">
              <div class="av">{u.username.slice(0, 1).toUpperCase()}</div>
              <div class="what"><b>{u.username}{#if u.id === auth.user.id}&nbsp;<em>(toi)</em>{/if}</b>
                <span class="detail">{plural(u.playlists, 'playlist', 'playlists')} · {plural(u.likes, 'like', 'likes')} · {plural(u.plays, 'écoute', 'écoutes')} · inscrit le {dateFr(u.createdAt)}</span></div>
              <span class={["role", u.role]}>{u.role === 'admin' ? 'Administrateur' : 'Utilisateur'}</span>
              {#if u.id !== auth.user.id}
                <button class="btn small" onclick={() => setRole(u)}>{u.role === 'admin' ? 'Retirer admin' : 'Passer admin'}</button>
              {/if}
              <button class="icon" title="Changer le mot de passe" onclick={() => resetPassword(u)}><Icon name="key" size={18} /></button>
              {#if u.id !== auth.user.id}<button class="icon" title="Supprimer le compte" onclick={() => removeUser(u)}><Icon name="trash" size={18} /></button>{/if}
            </div>
          {/each}
        </div>

        <h3>Créer un compte</h3>
        <form class="new" onsubmit={createUser}>
          <input placeholder="Nom d'utilisateur" bind:value={nu.username} required minlength="3" maxlength="32" autocomplete="off" />
          <input type="password" placeholder="Mot de passe (8 min.)" bind:value={nu.password} required minlength="8" autocomplete="new-password" />
          <select bind:value={nu.role}><option value="user">Utilisateur</option><option value="admin">Administrateur</option></select>
          <button class="btn primary">Créer</button>
        </form>
        {#if formError}<div class="err" role="alert">{formError}</div>{/if}
      {/if}
    {/if}
  {/if}
</Page>

<style>
  h1 { margin: 8px 0 20px; font-size: 40px; letter-spacing: -0.03em; }
  h3 { margin: 28px 0 10px; font-size: 18px; }
  .msg, .empty { color: var(--dim); padding: 48px 0; text-align: center; }
  .tabs { display: flex; gap: 8px; margin-bottom: 20px; }
  .tabs button { height: 34px; padding: 0 16px; border-radius: 500px; background: #ffffff1a; font-weight: 600; transition: background-color .15s, color .15s; }
  .tabs button:hover { background: #ffffff33; }
  .tabs button.on { background: #fff; color: #000; }
  .bar { display: flex; align-items: center; gap: 12px; margin-bottom: 8px; flex-wrap: wrap; }
  .sum { font-weight: 700; margin-right: auto; }
  .sum.good { color: var(--green); } .sum.mid { color: #f5b73d; } .sum.bad { color: var(--red); }
  .btn { display: inline-flex; align-items: center; gap: 8px; height: 36px; padding: 0 16px; border-radius: 500px; border: 1px solid #ffffff4d; font-weight: 700; transition: border-color .15s, background-color .15s; }
  .btn:hover:not(:disabled) { border-color: #fff; }
  .btn:disabled { opacity: .5; cursor: default; }
  .btn.small { height: 30px; padding: 0 12px; font-size: 13px; }
  .btn.primary { background: var(--green); color: #000; border-color: transparent; }
  .btn.more { margin: 12px auto 0; display: flex; }
  .table { display: flex; flex-direction: column; }
  .check { display: flex; align-items: center; gap: 14px; padding: 10px 12px; border-radius: 6px; transition: background-color .15s; }
  .check:hover { background: #ffffff0f; }
  .what { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .what b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .what em { color: var(--dim); font-weight: 400; font-style: normal; }
  .detail { color: var(--dim); font-size: 13px; overflow: hidden; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow-wrap: anywhere; }
  .ms, .size, .when, .fmt { color: var(--dim); font-size: 13px; font-variant-numeric: tabular-nums; flex: none; }
  .size { min-width: 72px; text-align: right; } .when { min-width: 80px; text-align: right; } .fmt { min-width: 36px; text-transform: uppercase; }
  .dot { width: 10px; height: 10px; border-radius: 50%; flex: none; background: #666; }
  .dot.ok { background: var(--green); } .dot.warn { background: #f5b73d; } .dot.error { background: var(--red); } .dot.off { background: #666; }
  .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 12px; }
  .stats div { background: #ffffff0f; border-radius: 8px; padding: 16px 18px; display: flex; flex-direction: column; gap: 2px; }
  .stats b { font-size: 28px; letter-spacing: -0.02em; }
  .stats span { color: var(--dim); }
  .path { color: var(--dim); } code { color: var(--text); word-break: break-all; }
  .warn { color: #f5b73d; }
  .filter, select, .new input { height: 38px; padding: 0 14px; border-radius: 6px; border: 1px solid #727272; background: #1a1a1a; color: var(--text); font-size: 14px; outline: 0; transition: border-color .15s; }
  .filter { flex: 1; min-width: 200px; }
  .filter:focus, select:focus, .new input:focus { border-color: var(--green); }
  .av { width: 36px; height: 36px; border-radius: 50%; background: var(--hover2); display: grid; place-items: center; font-weight: 800; flex: none; }
  .role { font-size: 12px; font-weight: 600; padding: 3px 10px; border-radius: 500px; background: #ffffff1a; flex: none; }
  .role.admin { background: #1ed7601f; color: var(--green); }
  .new { display: flex; gap: 10px; flex-wrap: wrap; }
  .new input { flex: 1; min-width: 160px; }
  .gc { background: #ffffff0f; border-radius: 8px; padding: 16px 18px; display: flex; flex-direction: column; gap: 14px; }
  .gc .row { display: flex; align-items: center; gap: 18px; flex-wrap: wrap; }
  .gc .hint { color: var(--dim); font-size: 13px; margin: 0; }
  .gc .hint b { color: var(--text); font-weight: 600; }
  .sw { display: inline-flex; align-items: center; gap: 8px; cursor: pointer; }
  .sw input { accent-color: var(--green); width: 16px; height: 16px; }
  .num { width: 84px; height: 34px; padding: 0 10px; margin: 0 6px; border-radius: 6px; border: 1px solid #727272; background: #1a1a1a; color: var(--text); outline: 0; }
  .num:focus { border-color: var(--green); }
  .err { color: var(--red); background: #f3727f1a; border-radius: 6px; padding: 10px 12px; margin-top: 10px; }
</style>
