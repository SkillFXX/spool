<script>
  import Icon from './Icon.svelte';
  import { fade } from 'svelte/transition';
  import { app, player, isLiked, toggleLike, togglePlay, next, prev, seek, setVolume, toggleShuffle, cycleRepeat } from '../lib/state.svelte.js';
  import { fmt } from '../lib/api.js';

  const t = $derived(app.current);
  // Le titre demandé n'est pas encore prêt : l'ancien continue, on indique discrètement le changement à venir.
  const soon = $derived(app.pending && app.pending !== t ? app.pending : null);
  const progress = $derived(player.dur ? (player.time / player.dur) * 100 : 0);
  const repeatTitle = $derived({ off: 'Activer la répétition', all: 'Répéter la file', one: 'Répéter ce titre' }[app.repeat]);
</script>

<footer>
  <div class="left">
    {#if t}
      {#key t}
        <div class="now" in:fade={{ duration: 220 }}>
          <img src={t.cover || ''} alt="" />
          <div class="meta">
            <a class="title" title={t.title} href="#/search/{encodeURIComponent(t.title + ' ' + t.artist)}">{t.title}</a>
            <div class="artist">
              {#if soon}
                <span class="soon" in:fade={{ duration: 200, delay: 250 }} title="« {soon.title} » est en cours de préparation : la lecture bascule dès qu'il est prêt"><i></i>Ensuite : {soon.title}</span>
              {:else if t.artistId}<a href="#/artist/{t.artistId}">{t.artist}</a>{:else}{t.artist}{/if}
            </div>
          </div>
          <button class={["icon", isLiked(t) && "liked"]} title={isLiked(t) ? 'Retirer des titres likés' : 'Ajouter aux titres likés'} onclick={() => toggleLike(t)}>
            <Icon name={isLiked(t) ? 'heartFill' : 'heart'} size={20} />
          </button>
        </div>
      {/key}
    {/if}
  </div>

  <div class="center">
    <div class="buttons">
      <button class={["icon", app.shuffle && "on"]} title="Lecture aléatoire" onclick={toggleShuffle}><Icon name="shuffle" size={20} /></button>
      <button class="icon" title="Précédent" onclick={prev}><Icon name="prev" /></button>
      <button class="play" title={player.paused ? 'Lecture' : 'Pause'} onclick={togglePlay}><Icon name={player.paused ? 'play' : 'pause'} size={22} /></button>
      <button class="icon" title="Suivant" onclick={() => next()}><Icon name="next" /></button>
      <button class={["icon", app.repeat !== 'off' && "on"]} title={repeatTitle} onclick={cycleRepeat}><Icon name={app.repeat === 'one' ? 'repeatOne' : 'repeat'} size={20} /></button>
    </div>
    <div class="seek">
      <span class="time">{fmt(player.time)}</span>
      <input type="range" min="0" max="1000" value={progress * 10} style:--p="{progress}%" oninput={(e) => seek(e.currentTarget.value / 1000)} />
      <span class="time">{fmt(player.dur)}</span>
    </div>
  </div>

  <div class="right">
    <button class={["icon", app.lyricsOpen && "on"]} title="Paroles" onclick={() => (app.lyricsOpen = !app.lyricsOpen)}><Icon name="lyrics" size={20} /></button>
    <button class={["icon", app.nowOpen && "on"]} title="Vue « À l'écoute »" onclick={() => (app.nowOpen = !app.nowOpen)}><Icon name="now" size={20} /></button>
    <Icon name="volume" size={20} />
    <input class="vol" type="range" min="0" max="100" value={player.volume * 100} style:--p="{player.volume * 100}%" oninput={(e) => setVolume(e.currentTarget.value / 100)} />
  </div>

</footer>

<style>
  footer { position: relative; grid-area: player; display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(0, 2fr) minmax(0, 1fr); align-items: center; padding: 0 8px; }
  .left { min-width: 0; }
  .now { display: flex; gap: 14px; align-items: center; min-width: 0; }
  .now img { width: 56px; height: 56px; border-radius: 4px; object-fit: cover; background: var(--hover2); flex: none; }
  .meta { min-width: 0; }
  .title { display: block; font-size: 15px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .title:hover, .artist a:hover { text-decoration: underline; }
  .artist { color: var(--dim); font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .center { display: flex; flex-direction: column; align-items: center; gap: 6px; max-width: 722px; width: 100%; margin: 0 auto; }
  .buttons { display: flex; align-items: center; gap: 16px; }
  .play { width: 36px; height: 36px; border-radius: 50%; background: #fff; color: #000; display: grid; place-items: center; transition: background-color .15s; }
  .play:hover { background: #e6e6e6; }
  .seek { display: flex; align-items: center; gap: 8px; width: 100%; color: var(--dim); font-size: 12px; font-variant-numeric: tabular-nums; }
  .time { min-width: 40px; }
  .time:first-child { text-align: right; }
  .right { display: flex; align-items: center; justify-content: flex-end; gap: 8px; color: var(--dim); min-width: 0; }
  .vol { flex: none; width: 100px; }
  .soon { display: inline-flex; align-items: center; gap: 6px; max-width: 100%; color: var(--dim); }
  .soon i { flex: none; width: 9px; height: 9px; border-radius: 50%; border: 1.5px solid #ffffff30; border-top-color: var(--green); animation: spin .8s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
  @media (max-width: 800px) { footer { grid-template-columns: 1fr; } .right { display: none; } }
</style>
