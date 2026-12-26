<!-- Paroles en grand, façon karaoké : la ligne chantée est mise en avant et suivie automatiquement ;
     un clic sur une ligne y emmène la lecture. Sources : LRCLIB (paroles synchronisées quand elles existent). -->
<script>
  import Loader from './Loader.svelte';
  import Icon from './Icon.svelte';
  import { app, player, seek } from '../lib/state.svelte.js';
  import { api, tint } from '../lib/api.js';

  const t = $derived(app.current);
  let data = $state(null);     // null = chargement ; sinon la réponse du serveur
  let failed = $state(false);

  // Charge les paroles du titre en cours (et à chaque changement de titre).
  $effect(() => {
    const ref = t?.ref;
    data = null; failed = false;
    if (!ref) return;
    const ctrl = new AbortController();
    api(`/tracks/${encodeURIComponent(ref)}/lyrics`, { signal: ctrl.signal })
      .then((d) => { if (d.error) failed = true; else data = d; })
      .catch((e) => { if (e.name !== 'AbortError') failed = true; });
    return () => ctrl.abort();
  });

  const lines = $derived(data?.synced || []);
  // Ligne en cours : la dernière dont l'horodatage est passé (avec 0,25 s d'avance, pour que l'œil la suive).
  const active = $derived.by(() => {
    const now = player.time + 0.25;
    let lo = 0, hi = lines.length - 1, ans = -1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (lines[mid].t <= now) { ans = mid; lo = mid + 1; } else hi = mid - 1;
    }
    return ans;
  });

  // Suivi automatique, sauf si l'utilisateur fait défiler lui-même (on le laisse tranquille 4 s).
  let box = $state(), pausedUntil = 0, programmatic = false;
  function userScroll() { if (!programmatic) pausedUntil = Date.now() + 4000; }
  $effect(() => {
    const i = active;
    if (!box || i < 0 || Date.now() < pausedUntil) return;
    const el = box.querySelector(`[data-i="${i}"]`);
    if (!el) return;
    programmatic = true;
    box.scrollTo({ top: el.offsetTop - box.clientHeight / 2 + el.clientHeight / 2, behavior: 'smooth' });
    setTimeout(() => (programmatic = false), 700);
  });

  const jump = (l) => { if (player.dur) { seek(Math.min(0.999, l.t / player.dur)); pausedUntil = 0; } };
</script>

<section style:--tint={tint(t?.title || '')} aria-label="Paroles">
  <header>
    <div><b>{t?.title}</b><span>{t?.artist}</span></div>
    <button class="x" title="Fermer les paroles" onclick={() => (app.lyricsOpen = false)}><Icon name="close" size={20} /></button>
  </header>

  <div class="body" bind:this={box} onwheel={userScroll} ontouchmove={userScroll}>
    {#if failed}
      <p class="msg">Impossible de récupérer les paroles pour le moment.</p>
    {:else if data === null}
      <Loader label="Recherche des paroles…" />
    {:else if data.instrumental}
      <p class="msg">Morceau instrumental</p>
    {:else if lines.length}
      <div class="lines">
        {#each lines as l, i (i)}
          <button class={["l", i === active && "on", i < active && "past"]} data-i={i} onclick={() => jump(l)}>{l.text || '♪'}</button>
        {/each}
      </div>
      <p class="src">Paroles : LRCLIB</p>
    {:else if data.plain}
      <p class="plain">{data.plain}</p>
      <p class="src">Paroles non synchronisées · LRCLIB</p>
    {:else}
      <p class="msg">Pas de paroles trouvées pour ce titre.</p>
    {/if}
  </div>
</section>

<style>
  section { grid-area: main; z-index: 5; display: flex; flex-direction: column; min-height: 0; border-radius: 8px; overflow: hidden;
    background: linear-gradient(180deg, var(--tint), #121212 85%); animation: fade .25s both; }
  @keyframes fade { from { opacity: 0; } to { opacity: 1; } }
  header { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 18px 24px 8px; }
  header div { display: flex; flex-direction: column; min-width: 0; }
  header b { font-size: 18px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  header span { color: #ffffffb3; font-size: 14px; }
  .x { width: 36px; height: 36px; border-radius: 50%; display: grid; place-items: center; flex: none; color: #fff; background: #0000004d; transition: background-color .15s; }
  .x:hover { background: #00000080; }
  .body { flex: 1; overflow: auto; mask-image: linear-gradient(transparent, #000 36px, #000 calc(100% - 36px), transparent); -webkit-mask-image: linear-gradient(transparent, #000 36px, #000 calc(100% - 36px), transparent); padding: 8px 32px 40vh; scroll-behavior: auto; }
  .lines { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; max-width: 760px; margin: 0 auto; padding-top: 30vh; }
  .l { text-align: left; font-size: clamp(22px, 3.2vw, 34px); font-weight: 800; line-height: 1.25; letter-spacing: -0.01em; color: #ffffff59;
    padding: 4px 0; transition: color .3s; overflow-wrap: anywhere; }
  .l.past { color: #ffffff8c; }
  .l.on { color: #fff; }
  .l:hover { color: #fff; }
  .plain { white-space: pre-wrap; max-width: 760px; margin: 0 auto; font-size: 20px; line-height: 1.6; font-weight: 600; }
  .msg { color: #ffffffb3; text-align: center; padding: 15vh 0; font-size: 18px; }
  .src { max-width: 760px; margin: 28px auto 0; color: #ffffff80; font-size: 12px; }
</style>
