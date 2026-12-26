<script>
  import TracksPage from '../components/TracksPage.svelte';
  import Cover from '../components/Cover.svelte';
  import Page from '../components/Page.svelte';
  import Loader from '../components/Loader.svelte';
  import { route, go } from '../lib/router.svelte.js';
  import { app, loadLibrary } from '../lib/state.svelte.js';
  import { openMenu } from '../lib/menu.svelte.js';
  import { api, plural } from '../lib/api.js';

  let p = $state(null);

  // Se recharge quand on change de playlist, ou quand son contenu change (app.rev).
  $effect(() => {
    const id = route.a;
    app.rev;
    api('/playlists/' + id).then((r) => (p = r)).catch(() => (p = { error: true }));
  });

  const mine = $derived(!!p?.editable);
  const minutes = $derived(Math.round((p?.tracks || []).reduce((s, t) => s + (t.duration || 0), 0) / 60));

  async function rename() {
    const name = prompt('Nom de la playlist', p.name);
    if (!name?.trim()) return;
    await api('/playlists/' + p.id, { method: 'PATCH', body: { name } });
    await loadLibrary();
    app.rev++;
  }
  async function remove() {
    if (!confirm(`Supprimer « ${p.name} » ?`)) return;
    await api('/playlists/' + p.id, { method: 'DELETE' });
    await loadLibrary();
    go('#/home');
  }
  async function removeTrack(t) {
    await api(`/playlists/${p.id}/tracks/${t.id}`, { method: 'DELETE' });
    await loadLibrary();
    app.rev++;
  }
</script>

{#if !p}
  <Page name="playlist"><Loader /></Page>
{:else if p.error}
  <Page name="playlist"><div class="msg">Playlist introuvable.</div></Page>
{:else}
  <TracksPage
    kind="Playlist" title={p.name} tintName={p.name} list={p.tracks || []}
    meta={plural(p.count, 'titre', 'titres') + (minutes ? `, ${minutes} min` : '') + (p.description ? ' · ' + p.description : '')}
    ctx={{ playlistId: p.id, onRemove: mine ? removeTrack : null }}
    onRename={mine && p.kind === 'user' ? rename : null}
    onMenu={mine ? (e) => openMenu(e, [{ label: 'Supprimer la playlist', fn: remove }]) : null}>
    {#snippet cover()}<Cover url={p.cover} name={p.name} iconSize={64} />{/snippet}
  </TracksPage>
{/if}

<style>
  .msg { color: var(--dim); padding: 48px 0; text-align: center; }
</style>
