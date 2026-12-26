<!-- Mini visualiseur : trois barres (graves, médiums, aigus) qui suivent le son réellement joué.
     En pause elles se figent. Si le navigateur ne peut pas analyser le son, une animation douce prend le relais. -->
<script>
  import { player, levels } from '../lib/state.svelte.js';

  let bars = $state([]);
  let live = $state(true);

  $effect(() => {
    if (player.paused) {
      bars.forEach((b) => b && (b.style.transform = 'scaleY(.3)'));
      return;
    }
    const out = [0, 0, 0];
    const shown = [0.3, 0.3, 0.3];
    let raf;
    const tick = () => {
      if (!levels(out)) { live = false; return; }
      live = true;
      for (let k = 0; k < 3; k++) {
        // monte vite, redescend doucement : plus agréable à l'œil
        shown[k] = Math.max(0.12 + out[k] * 0.88, shown[k] - 0.06);
        if (bars[k]) bars[k].style.transform = `scaleY(${shown[k].toFixed(3)})`;
      }
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  });
</script>

<span class={["eq", !live && !player.paused && "fallback"]} aria-hidden="true">
  <i bind:this={bars[0]}></i><i bind:this={bars[1]}></i><i bind:this={bars[2]}></i>
</span>

<style>
  .eq { display: flex; align-items: flex-end; justify-content: space-between; width: 13px; height: 14px; }
  i { flex: none; width: 3px; height: 14px; background: var(--green); border-radius: 1px; transform-origin: bottom; transform: scaleY(.3); transition: transform .08s linear; }
  .fallback i { animation: bounce 1s infinite ease-in-out; }
  .fallback i:nth-child(2) { animation-delay: -.4s; } .fallback i:nth-child(3) { animation-delay: -.8s; }
  @keyframes bounce { 0%, 100% { transform: scaleY(.25); } 50% { transform: scaleY(1); } }
</style>
