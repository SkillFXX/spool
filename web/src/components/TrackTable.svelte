<!-- Tableau de titres. Un clic sur « # », « Titre », « Album » ou la durée trie : croissant, décroissant, puis ordre d'origine.
     La lecture suit l'ordre affiché (comme sur Spotify). -->
<script>
  import Icon from './Icon.svelte';
  import TrackRow from './TrackRow.svelte';

  // limit : n'afficher que les n premiers (la lecture garde toute la liste). sortable=false : ordre imposé (ex. popularité).
  let { list, ctx = {}, sortable = true, limit = 0 } = $props();

  let key = $state(''); // '' = ordre d'origine | title | album | duration
  let dir = $state(1);

  const text = (v) => (v || '').toString();
  const sorted = $derived.by(() => {
    if (!key) return list;
    const get = { title: (t) => text(t.title), album: (t) => text(t.album), duration: (t) => t.duration || 0 }[key];
    return [...list].sort((a, b) => {
      const x = get(a), y = get(b);
      const c = typeof x === 'number' ? x - y : x.localeCompare(y, 'fr', { numeric: true, sensitivity: 'base' });
      return c * dir || text(a.title).localeCompare(text(b.title), 'fr');
    });
  });
  const shown = $derived(limit ? sorted.slice(0, limit) : sorted);

  function sortBy(k) {
    if (!sortable) return;
    if (k === '' || (key === k && dir === -1)) { key = ''; dir = 1; }
    else if (key === k) dir = -1;
    else { key = k; dir = 1; }
  }
  const mark = (k) => (key === k ? (dir === 1 ? 'chevronUp' : 'chevronDown') : '');
</script>

{#if list.length}
  <div class="head">
    <button class={["c", "num", !key && "on"]} disabled={!sortable} title="Ordre d'origine" onclick={() => sortBy('')}>#</button>
    <button class={["c", key === 'title' && "on"]} disabled={!sortable} onclick={() => sortBy('title')}>Titre{#if mark('title')}<Icon name={mark('title')} size={14} />{/if}</button>
    <button class={["c", "al", key === 'album' && "on"]} disabled={!sortable} onclick={() => sortBy('album')}>Album{#if mark('album')}<Icon name={mark('album')} size={14} />{/if}</button>
    <div></div>
    <button class={["c", "end", key === 'duration' && "on"]} disabled={!sortable} title="Durée" onclick={() => sortBy('duration')}>
      {#if mark('duration')}<Icon name={mark('duration')} size={14} />{/if}<Icon name="clock" size={18} />
    </button>
  </div>
  {#each shown as t, i (t.ref + ':' + i)}<TrackRow {t} list={sorted} {i} {ctx} />{/each}
{:else}
  <div class="empty">Aucun titre pour le moment.</div>
{/if}

<style>
  .head { display: grid; grid-template-columns: var(--cols); gap: 16px; align-items: center; padding: 0 16px; height: 36px; color: var(--dim); font-size: 13px; border-bottom: 1px solid #ffffff1a; margin-bottom: 8px; position: sticky; top: 0; background: var(--panel); z-index: 1; }
  .c.al { display: var(--album); }
  .c { display: flex; align-items: center; gap: 4px; min-width: 0; text-align: left; transition: color .15s; }
  .c:not(:disabled):hover, .c.on { color: var(--text); }
  .c:disabled { cursor: default; }
  .num { justify-content: center; }
  .end { justify-content: flex-end; padding-right: 36px; }
  .empty { color: var(--dim); padding: 48px 0; text-align: center; }
  @media (max-width: 800px) { .head { grid-template-columns: 32px minmax(0, 1fr) 90px; } .al, .head > div { display: none; } }
</style>
