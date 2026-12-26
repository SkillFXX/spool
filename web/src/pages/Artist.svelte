<!-- Page d'un artiste : titres populaires, albums, artistes similaires. -->
<script>
  import Page from '../components/Page.svelte';
  import Loader from '../components/Loader.svelte';
  import Icon from '../components/Icon.svelte';
  import Shelf from '../components/Shelf.svelte';
  import Card from '../components/Card.svelte';
  import Cover from '../components/Cover.svelte';
  import TrackTable from '../components/TrackTable.svelte';
  import { route, go } from '../lib/router.svelte.js';
  import { player, playList, togglePlay, isCurrent } from '../lib/state.svelte.js';
  import { api } from '../lib/api.js';

  let a = $state(null);
  let error = $state('');
  let all = $state(false);

  $effect(() => {
    const id = route.a;
    a = null; error = ''; all = false;
    api('/artists/' + id).then((r) => (a = r)).catch((e) => (error = e.message));
  });

  const here = $derived(!!a && a.top.some(isCurrent));
  const play = () => (here ? togglePlay() : a.top.length && playList(a.top, 0));

  async function playAlbum(id) {
    const al = await api('/albums/' + id);
    if (al.tracks.length) playList(al.tracks, 0);
  }
  const fans = (n) => (n ? n.toLocaleString('fr-FR') + ' fans' : '');
</script>

{#if error}
  <Page name="artist"><div class="msg">Artiste introuvable ({error}).</div></Page>
{:else if !a}
  <Page name="artist"><Loader label="Chargement de l'artiste…" /></Page>
{:else}
  <Page name={a.name}>
    <div class="hero">
      <div class="photo"><Cover url={a.picture} name={a.name} iconSize={80} /></div>
      <div class="info">
        <small>Artiste</small>
        <h1>{a.name}</h1>
        <div class="meta">{fans(a.fans)}</div>
      </div>
    </div>

    <div class="bar">
      <button class="big" title={here && !player.paused ? 'Pause' : 'Lecture'} onclick={play}><Icon name={here && !player.paused ? 'pause' : 'play'} size={28} /></button>
    </div>

    {#if a.top.length}
      <h2>Titres populaires</h2>
      <TrackTable list={a.top} sortable={false} limit={all ? 0 : 5} />
      {#if a.top.length > 5}<button class="toggle" onclick={() => (all = !all)}>{all ? 'Afficher moins' : 'Afficher plus'}</button>{/if}
    {/if}

    {#if a.albums.length}
      <Shelf title="Albums et singles">
        {#each a.albums as al (al.id)}
          <Card title={al.title} sub={al.year || ''} onopen={() => go('#/album/' + al.id)} onplay={() => playAlbum(al.id)}>
            {#snippet cover()}<Cover url={al.cover} name={al.title} iconSize={48} />{/snippet}
          </Card>
        {/each}
      </Shelf>
    {/if}

    {#if a.related.length}
      <Shelf title="Les fans aiment aussi">
        {#each a.related as r (r.id)}
          <Card round title={r.name} sub="Artiste" onopen={() => go('#/artist/' + r.id)}>
            {#snippet cover()}<Cover url={r.picture} name={r.name} iconSize={48} />{/snippet}
          </Card>
        {/each}
      </Shelf>
    {/if}
  </Page>
{/if}

<style>
  .msg { color: var(--dim); padding: 48px 0; text-align: center; }
  .hero { display: flex; align-items: flex-end; gap: 24px; padding: 32px 0 8px; }
  .photo { width: 232px; height: 232px; border-radius: 50%; overflow: hidden; box-shadow: 0 4px 60px #00000080; flex: none; }
  small { font-weight: 700; }
  h1 { font-size: clamp(32px, 6vw, 80px); margin: 4px 0 12px; line-height: 1.05; letter-spacing: -0.03em; font-weight: 900; overflow-wrap: anywhere; }
  .meta { color: var(--dim); }
  .bar { padding: 16px 0 8px; }
  .big { width: 56px; height: 56px; border-radius: 50%; background: var(--green); color: #000; display: grid; place-items: center; transition: background-color .15s; }
  .big:hover { background: #3be477; }
  h2 { margin: 16px 0 8px; font-size: 24px; }
  .toggle { margin: 8px 16px; color: var(--dim); font-weight: 700; transition: color .15s; }
  .toggle:hover { color: var(--text); }
  @media (max-width: 800px) { .hero { flex-direction: column; align-items: flex-start; } }
</style>
