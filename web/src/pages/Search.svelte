<!-- Recherche : ta bibliothèque + tout le catalogue. Un titre du catalogue n'est téléchargé que si tu le lances. -->
<script>
  import Page from '../components/Page.svelte';
  import TrackTable from '../components/TrackTable.svelte';
  import Cover from '../components/Cover.svelte';
  import Shelf from '../components/Shelf.svelte';
  import Card from '../components/Card.svelte';
  import Loader from '../components/Loader.svelte';
  import { route, go } from '../lib/router.svelte.js';
  import { api, shortName, hash } from '../lib/api.js';

  let results = $state(null); // null = pas encore de réponse
  let artists = $state([]);
  let charts = $state([]);
  let failed = $state('');

  $effect(() => {
    const q = route.a.trim();
    failed = '';
    if (!q) {
      results = null;
      api('/charts').then((c) => (charts = c)).catch(() => {});
      return;
    }
    // Chaque nouvelle frappe annule la requête précédente : une vieille réponse ne peut plus écraser la nouvelle.
    const ctrl = new AbortController();
    api('/search?q=' + encodeURIComponent(q), { signal: ctrl.signal })
      .then((r) => { results = [...r.library, ...r.catalog]; artists = r.artists || []; })
      .catch((e) => { if (e.name !== 'AbortError') failed = e.message; });
    return () => ctrl.abort();
  });

  const bg = (name) => { const h = hash(name) % 360; return `linear-gradient(135deg,hsl(${h} 60% 35%),hsl(${(h + 50) % 360} 65% 50%))`; };
</script>

<Page name="search">
  {#if !route.a.trim()}
    <h2>Parcourir tout</h2>
    <div class="browse">
      {#each charts as c (c.id)}
        <button class="b" style:background={bg(c.name)} onclick={() => go('#/chart/' + encodeURIComponent(c.id))}>{shortName(c.name)}</button>
      {/each}
    </div>
  {:else if failed}
    <div class="msg">Recherche impossible : {failed}</div>
  {:else if results === null}
    <Loader label="Recherche…" />
  {:else if results.length || artists.length}
    {#if artists.length}
      <Shelf title="Artistes">
        {#each artists as a (a.id)}
          <Card round title={a.name} sub="Artiste" onopen={() => go('#/artist/' + a.id)}>
            {#snippet cover()}<Cover url={a.picture} name={a.name} iconSize={48} />{/snippet}
          </Card>
        {/each}
      </Shelf>
    {/if}
    {#if results.length}<h2 class="titles">Titres</h2><TrackTable list={results} ctx={{ radio: true }} />{/if}
  {:else}
    <div class="msg">Aucun résultat pour « {route.a} »</div>
  {/if}
</Page>

<style>
  h2 { margin: 0 0 8px; font-size: 24px; }
  .msg { color: var(--dim); padding: 48px 0; text-align: center; }
  .browse { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 16px; margin-top: 16px; }
  .b { height: 190px; border-radius: 8px; padding: 16px; font-size: 22px; font-weight: 800; text-align: left; line-height: 1.1; align-items: flex-start; display: flex; overflow: hidden; }
  .b { transition: filter .15s; }
  .b:hover { filter: brightness(1.12); }
  .titles { margin-top: 24px; }
</style>
