<script>
  import Cover from '../components/Cover.svelte';
  import Page from '../components/Page.svelte';
  import Shelf from '../components/Shelf.svelte';
  import Card from '../components/Card.svelte';
  import Tile from '../components/Tile.svelte';
  import Loader from '../components/Loader.svelte';
  import { app, home, playList, loadHome } from '../lib/state.svelte.js';
  import { go } from '../lib/router.svelte.js';
  import { api, shortName } from '../lib/api.js';

  // Les données vivent dans l'état partagé (`home`) : elles survivent aux changements de page,
  // donc revenir ici réaffiche tout de suite l'ancien contenu, puis le rafraîchit en silence si nécessaire.
  $effect(() => { loadHome(); });
  const charts = $derived(home.charts);
  const sections = $derived(home.sections);

  // Tuiles du haut : titres likés, tes playlists, puis les classements pas encore enregistrés (8 max).
  const tiles = $derived.by(() => {
    const saved = new Set(app.playlists.map((p) => p.name));
    const out = [];
    if (app.likedCount) out.push({ href: '#/liked', title: 'Titres likés', liked: true });
    for (const p of app.playlists) out.push({ href: '#/playlist/' + p.id, title: p.name, url: p.cover, name: p.name });
    for (const c of charts) if (!saved.has(c.name)) out.push({ href: '#/chart/' + encodeURIComponent(c.id), title: shortName(c.name), name: c.name });
    return out.slice(0, 8);
  });

  async function playChart(c) { playList(await api('/chart?id=' + encodeURIComponent(c.id)), 0); }
</script>

<Page name="home">
  <div class="tiles">
    {#each tiles as t (t.href)}
      <Tile href={t.href} title={t.title}>
        {#snippet cover()}
          {#if t.liked}<Cover name="liked" icon="heartFill" iconSize={24} fixed="--c1:#450af5;--c2:#c4efd9" />
          {:else}<Cover url={t.url} name={t.name} />{/if}
        {/snippet}
      </Tile>
    {/each}
  </div>

  {#if home.loading && !sections.length}<Loader label="Préparation de tes recommandations…" />{/if}

  {#each sections as s (s.title)}
    <Shelf title={s.title} subtitle={s.subtitle}>
      {#each s.tracks as t, i (t.ref + ':' + i)}
        <Card title={t.title} sub={t.artist} why={t.reason} onopen={() => playList(s.tracks, i)} onplay={() => playList(s.tracks, i)}>
          {#snippet cover()}<Cover url={t.cover} name={t.title} iconSize={48} />{/snippet}
        </Card>
      {/each}
    </Shelf>
  {/each}

  {#if charts.length}
    <Shelf title="Classements du moment" subtitle="Mis à jour automatiquement">
      {#each charts.slice(0, 10) as c (c.id)}
        <Card title={shortName(c.name)} sub={c.source} onopen={() => go('#/chart/' + encodeURIComponent(c.id))} onplay={() => playChart(c)}>
          {#snippet cover()}<Cover name={c.name} label={shortName(c.name)} />{/snippet}
        </Card>
      {/each}
    </Shelf>
  {/if}
</Page>

<style>
  .tiles { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 8px; }
</style>
