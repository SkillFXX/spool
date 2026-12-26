<!-- Panneau de gauche : tes playlists, rien d'autre. -->
<script>
  import Icon from './Icon.svelte';
  import Cover from './Cover.svelte';
  import { app, createPlaylist } from '../lib/state.svelte.js';
  import { route, go } from '../lib/router.svelte.js';
  import { plural } from '../lib/api.js';

  async function create() { go('#/playlist/' + (await createPlaylist())); }
  const isOn = (page, id = '') => route.page === page && route.a === String(id);
</script>

<aside>
  <div class="head">
    <div class="title"><Icon name="library" /><b>Bibliothèque</b></div>
    <button class="pill" onclick={create}><Icon name="plus" size={18} />Créer</button>
  </div>

  {#if app.likedCount}
    <a class={["item", isOn('liked') && "on"]} href="#/liked">
      <div class="cv"><Cover name="liked" icon="heartFill" iconSize={22} fixed="--c1:#450af5;--c2:#c4efd9" /></div>
      <div class="txt"><div class="nm">Titres likés</div><div class="sb">Playlist · {plural(app.likedCount, 'titre', 'titres')}</div></div>
    </a>
  {/if}
  {#each app.playlists as p (p.id)}
    <a class={["item", isOn('playlist', p.id) && "on"]} href="#/playlist/{p.id}">
      <div class="cv"><Cover url={p.cover} name={p.name} /></div>
      <div class="txt"><div class="nm">{p.name}</div><div class="sb">{p.kind === 'chart' ? 'Classement' : 'Playlist'} · {plural(p.count, 'titre', 'titres')}</div></div>
    </a>
  {:else}
    {#if !app.likedCount}<div class="empty">Crée ta première playlist, ou aime un titre : il apparaîtra ici.</div>{/if}
  {/each}
</aside>

<style>
  aside { grid-area: lib; background: var(--panel); border-radius: 8px; overflow: auto; padding-bottom: 8px; }
  .head { display: flex; justify-content: space-between; align-items: center; padding: 16px 16px 8px; position: sticky; top: 0; background: var(--panel); z-index: 2; }
  .title { display: flex; align-items: center; gap: 10px; color: var(--dim); }
  .title b { font-size: 15px; }
  .pill { display: inline-flex; align-items: center; gap: 6px; height: 34px; padding: 0 14px; border-radius: 500px; background: var(--hover); font-weight: 700; }
  .pill { transition: background-color .15s; }
  .pill:hover { background: var(--hover2); }
  .item { display: flex; gap: 12px; align-items: center; padding: 8px; margin: 0 8px; border-radius: 6px; }
  .item { transition: background-color .15s; }
  .item:hover { background: var(--hover); }
  .item.on { background: var(--hover2); }
  .cv { width: 48px; height: 48px; border-radius: 4px; flex: none; overflow: hidden; }
  .txt { min-width: 0; }
  .nm { font-size: 15px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sb { color: var(--dim); font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .empty { color: var(--dim); padding: 24px; }
  @media (max-width: 800px) { aside { display: none; } }
</style>
