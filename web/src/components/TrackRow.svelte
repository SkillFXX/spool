<!-- Une ligne de la liste de titres : numéro / lecture, pochette, titre, album, état, like, durée, menu. -->
<script>
  import Icon from './Icon.svelte';
  import Cover from './Cover.svelte';
  import Eq from './Eq.svelte';
  import StatusBadge from './StatusBadge.svelte';
  import { playList, playRadio, togglePlay, player, isCurrent, isPending, isLiked, toggleLike } from '../lib/state.svelte.js';
  import { openTrackMenu } from '../lib/menu.svelte.js';
  import { fmt } from '../lib/api.js';

  // list/i : la liste affichée et la position, pour lancer la lecture à partir de ce titre
  // ctx : { playlistId, onRemove } quand la liste est une playlist
  let { t, list, i, ctx = {} } = $props();

  const current = $derived(isCurrent(t));
  const pending = $derived(isPending(t));
  const liked = $derived(isLiked(t));
  const showsPause = $derived(current && !player.paused && !pending);
  // Le titre en cours : un clic le met en pause / le relance. Les autres : on le lance.
  const activate = () => (current && !pending ? togglePlay() : ctx.radio ? playRadio(t) : playList(list, i));
</script>

<div class={["row", current && "playing", pending && "pending"]} role="row" tabindex="-1" ondblclick={activate} oncontextmenu={(e) => openTrackMenu(e, t, ctx)}>
  <div class="num">
    {#if pending}
      <span class="wait" title="Le titre arrive…"></span>
    {:else}
      <span class="n">{#if current}<Eq />{:else}{i + 1}{/if}</span>
      <button class="pl" title={showsPause ? 'Pause' : 'Lecture'} onclick={activate}><Icon name={showsPause ? 'pause' : 'play'} size={18} /></button>
    {/if}
  </div>

  <div class="tt">
    <div class="cv"><Cover url={t.cover} name={t.title} iconSize={18} /></div>
    <div class="txt">
      <div class="name" title={t.title}>{t.title}</div>
      <div class="artist" title={t.artist}>
        {#if t.artistId}<a class="ar" href="#/artist/{t.artistId}">{t.artist}</a>{:else}{t.artist}{/if}{#if t.reason}<span class="why"> · {t.reason}</span>{/if}
      </div>
    </div>
  </div>

  <div class="album" title={t.album || ''}>{t.album || ''}</div>

  <div class="stat"><StatusBadge {t} /></div>

  <div class="end">
    <button class={["icon", liked && "liked"]} title={liked ? 'Retirer des titres likés' : 'Ajouter aux titres likés'} onclick={() => toggleLike(t)}>
      <Icon name={liked ? 'heartFill' : 'heart'} size={20} />
    </button>
    <span class="dur">{t.duration ? fmt(t.duration) : ''}</span>
    <button class="icon more" title="Plus d'options" onclick={(e) => openTrackMenu(e, t, ctx)}><Icon name="more" size={20} /></button>
  </div>
</div>

<style>
  .row { user-select: none; display: grid; grid-template-columns: var(--cols); gap: 16px; align-items: center; padding: 0 16px; height: 56px; border-radius: 4px; color: var(--dim); transition: background-color .15s; }
  .row:hover { background: #ffffff1a; }
  .n { display: grid; place-items: center; }
  .num { display: grid; place-items: center; height: 100%; font-variant-numeric: tabular-nums; }
  .num > * { grid-area: 1 / 1; }
  .pl { display: none; color: var(--text); }
  .row:hover .n { display: none; }
  .row:hover .pl { display: grid; }
  .playing .name { color: var(--green); }
  .wait { width: 14px; height: 14px; border-radius: 50%; border: 2px solid #ffffff2e; border-top-color: var(--green); animation: spin .8s linear infinite; }
  .pending .name { color: var(--green); }

  .tt { display: flex; gap: 12px; align-items: center; min-width: 0; }
  .cv { width: 40px; height: 40px; border-radius: 4px; overflow: hidden; flex: none; }
  .txt { min-width: 0; flex: 1; }
  /* le titre se coupe avec « … » au lieu de déborder sur les autres colonnes */
  .name { color: var(--text); font-size: 16px; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .artist, .album { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .album { display: var(--album); }
  .stat { display: flex; justify-content: flex-start; }
  .row:hover .artist { color: var(--text); }
  .ar:hover { text-decoration: underline; }
  .why { color: var(--dim); }

  .end { display: flex; align-items: center; justify-content: flex-end; gap: 12px; }
  .end .icon { opacity: 0; transition: opacity .15s, color .15s; }
  .row:hover .end .icon, .end .icon.liked { opacity: 1; }
  .dur { font-variant-numeric: tabular-nums; min-width: 36px; text-align: right; }
  @keyframes spin { to { transform: rotate(360deg); } }

  @media (max-width: 800px) { .row { grid-template-columns: 32px minmax(0, 1fr) 90px; } .album, .stat { display: none; } }
</style>
