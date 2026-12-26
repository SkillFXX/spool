<!-- Panneau de droite « À l'écoute » : pochette, pourquoi ce titre, suite de la file. -->
<script>
  import Cover from './Cover.svelte';
  import { app, playIndex } from '../lib/state.svelte.js';

  const t = $derived(app.current);
  const upcoming = $derived(app.queue.slice(app.idx + 1, app.idx + 6));
</script>

{#if app.nowOpen && t}
  <aside>
    <div class="head">À l'écoute</div>
    <div class="cover"><Cover url={t.cover} name={t.title} iconSize={64} /></div>
    <div class="title">{t.title}</div>
    <div class="artist">{#if t.artistId}<a href="#/artist/{t.artistId}">{t.artist}</a>{:else}{t.artist}{/if}</div>
    {#if t.reason}<div class="reason">{t.reason}</div>{/if}
    {#if upcoming.length}
      <h4>À suivre</h4>
      {#each upcoming as n, k}
        <button class="nx" onclick={() => playIndex(app.idx + 1 + k)}>
          <div class="cv"><Cover url={n.cover} name={n.title} iconSize={18} /></div>
          <div class="txt"><div>{n.title}</div><div class="a">{n.artist}</div></div>
        </button>
      {/each}
    {/if}
  </aside>
{/if}

<style>
  aside { grid-area: now; width: 340px; background: var(--panel); border-radius: 8px; overflow: auto; padding: 16px; }
  .head { font-weight: 700; font-size: 16px; margin-bottom: 16px; }
  .cover { width: 100%; aspect-ratio: 1; border-radius: 8px; overflow: hidden; }
  .title { font-size: 24px; font-weight: 800; line-height: 1.15; margin-top: 16px; overflow-wrap: anywhere; }
  .artist a:hover { text-decoration: underline; }
  .artist { color: var(--dim); margin-top: 4px; font-size: 16px; }
  .reason { background: var(--hover); border-radius: 8px; padding: 12px 14px; color: var(--dim); margin: 16px 0; }
  h4 { margin: 20px 0 8px; font-size: 16px; }
  .nx { display: flex; gap: 10px; align-items: center; padding: 6px; border-radius: 6px; width: 100%; text-align: left; transition: background-color .15s; }
  .nx:hover { background: var(--hover); }
  .cv { width: 40px; height: 40px; border-radius: 4px; overflow: hidden; flex: none; }
  .txt { min-width: 0; } .txt > div { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .a { color: var(--dim); font-size: 13px; }
  @media (max-width: 1100px) { aside { display: none; } }
</style>
