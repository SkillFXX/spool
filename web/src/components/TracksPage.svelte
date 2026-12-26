<!-- Page « liste de titres » commune aux playlists, titres likés et classements :
     en-tête (pochette, titre), barre d'actions, tableau. La pochette et les actions en plus sont des snippets. -->
<script>
  import Icon from './Icon.svelte';
  import Page from './Page.svelte';
  import TrackTable from './TrackTable.svelte';
  import { app, player, playList, togglePlay, isCurrent } from '../lib/state.svelte.js';

  // by : { name, href } pour un lien (artiste d'un album) devant la ligne de détails
  let { kind, title, tintName, list, meta, by = null, ctx = {}, onRename = null, onMenu = null, cover, extra } = $props();

  // Si un titre de cette liste est en cours de lecture, le gros bouton sert de pause / reprise.
  const here = $derived(list.some(isCurrent));
  const play = () => (here ? togglePlay() : list.length && playList(list, 0));
  function shuffle() {
    if (!list.length) return;
    app.shuffle = true;
    playList(list, Math.floor(Math.random() * list.length));
  }
</script>

<Page name={tintName}>
  <div class="hero">
    <div class="cv">{@render cover()}</div>
    <div class="info">
      <small>{kind}</small>
      {#if onRename}
        <button class="h1 edit" title="Renommer" onclick={onRename}>{title}</button>
      {:else}
        <h1>{title}</h1>
      {/if}
      <div class="meta">{#if by}<a class="by" href={by.href}>{by.name}</a> · {/if}{meta}</div>
    </div>
  </div>

  <div class="bar">
    <button class="big" title={here && !player.paused ? 'Pause' : 'Lecture'} onclick={play}><Icon name={here && !player.paused ? 'pause' : 'play'} size={28} /></button>
    <button class="icon" title="Lecture aléatoire" onclick={shuffle}><Icon name="shuffle" size={28} /></button>
    {@render extra?.()}
    {#if onMenu}<button class="icon" title="Plus d'options" onclick={onMenu}><Icon name="more" size={32} /></button>{/if}
  </div>

  <TrackTable {list} {ctx} />
</Page>

<style>
  .hero { display: flex; align-items: flex-end; gap: 24px; padding: 32px 0 24px; }
  .cv { width: 232px; height: 232px; border-radius: 4px; overflow: hidden; box-shadow: 0 4px 60px #00000080; flex: none; font-size: 32px; }
  small { font-weight: 700; }
  h1, .h1 { font-size: clamp(32px, 6vw, 80px); margin: 4px 0 12px; line-height: 1.05; letter-spacing: -0.03em; font-weight: 900; overflow-wrap: anywhere; text-align: left; display: block; }
  .edit { cursor: text; }
  .meta { color: var(--dim); }
  .bar { display: flex; align-items: center; gap: 24px; padding: 16px 0; }
  .big { width: 56px; height: 56px; border-radius: 50%; background: var(--green); color: #000; display: grid; place-items: center; }
  .big { transition: background-color .15s; }
  .big:hover { background: #3be477; }
  .by { font-weight: 700; color: var(--text); }
  .by:hover { text-decoration: underline; }
  .bar .icon { height: 40px; min-width: 40px; }
  @media (max-width: 800px) { .hero { flex-direction: column; align-items: flex-start; } }
</style>
