<!-- Étagère horizontale de cartes (accueil, artiste). Défilement : flèches au survol, flèches du clavier,
     molette horizontale / Maj + molette, ou glisser sur un écran tactile. -->
<script>
  import Icon from './Icon.svelte';

  let { title, subtitle = '', children } = $props();

  let row = $state();
  let canLeft = $state(false);
  let canRight = $state(false);

  function update() {
    if (!row) return;
    canLeft = row.scrollLeft > 4;
    canRight = row.scrollLeft + row.clientWidth < row.scrollWidth - 4;
  }
  // Les cartes arrivent après coup (chargement) : on réévalue quand la taille change.
  $effect(() => {
    if (!row) return;
    const ro = new ResizeObserver(update);
    ro.observe(row);
    for (const c of row.children) ro.observe(c);
    update();
    return () => ro.disconnect();
  });

  const scrollBy = (dir) => row.scrollBy({ left: dir * row.clientWidth * 0.8, behavior: 'smooth' });
  function onkey(e) {
    if (e.key === 'ArrowRight') { scrollBy(1); e.preventDefault(); }
    if (e.key === 'ArrowLeft') { scrollBy(-1); e.preventDefault(); }
  }
</script>

<section>
  <div class="head"><h2>{title}</h2>{#if subtitle}<span>{subtitle}</span>{/if}</div>
  <div class="wrap">
    {#if canLeft}<button class="arrow l" title="Précédent" onclick={() => scrollBy(-1)}><Icon name="chevronLeft" size={22} /></button>{/if}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="row" bind:this={row} onscroll={update} onkeydown={onkey} role="group" tabindex="-1">{@render children()}</div>
    {#if canRight}<button class="arrow r" title="Suivant" onclick={() => scrollBy(1)}><Icon name="chevronRight" size={22} /></button>{/if}
  </div>
</section>

<style>
  section { margin-top: 28px; }
  .head { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 4px; gap: 16px; }
  h2 { margin: 0; font-size: 24px; letter-spacing: -0.01em; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  span { color: var(--dim); white-space: nowrap; }
  .wrap { position: relative; }
  .row { display: grid; grid-auto-flow: column; grid-auto-columns: 180px; gap: 8px; overflow-x: auto; margin: 0 -12px; padding: 8px 12px 12px; scrollbar-width: none; scroll-behavior: smooth; outline: 0; }
  .row::-webkit-scrollbar { display: none; }
  .arrow { position: absolute; top: 72px; z-index: 2; width: 40px; height: 40px; border-radius: 50%; background: #181818e6; color: var(--text); display: grid; place-items: center; box-shadow: 0 2px 12px #000000a0; opacity: 0; transition: opacity .15s, background-color .15s; }
  .arrow:hover { background: #2a2a2a; }
  .l { left: -8px; } .r { right: -8px; }
  .wrap:hover .arrow, .arrow:focus-visible { opacity: 1; }
</style>
