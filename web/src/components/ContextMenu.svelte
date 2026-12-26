<script>
  import { menu, closeMenu } from '../lib/menu.svelte.js';

  let box = $state();
  let pos = $state({ x: 0, y: 0 });

  // Garde le menu dans la fenêtre (mesuré une fois affiché).
  $effect(() => {
    if (!menu.open || !box) return;
    const r = box.getBoundingClientRect();
    pos = { x: Math.min(menu.x, innerWidth - r.width - 8), y: Math.min(menu.y, innerHeight - r.height - 8) };
  });
</script>

<svelte:window onclick={closeMenu} onkeydown={(e) => e.key === 'Escape' && closeMenu()} oncontextmenu={closeMenu} />

{#if menu.open}
  <div class="ctx" bind:this={box} style:left="{pos.x}px" style:top="{pos.y}px" role="menu">
    {#each menu.items as it}
      {#if it.sep}<hr />
      {:else if it.head}<div class="head">{it.head}</div>
      {:else}<button role="menuitem" onclick={() => { closeMenu(); it.fn(); }}>{it.label}</button>{/if}
    {/each}
  </div>
{/if}

<style>
  .ctx { position: fixed; z-index: 50; min-width: 220px; max-height: 70vh; overflow: auto; background: #282828; border-radius: 6px; padding: 4px; box-shadow: 0 16px 24px #0000004d; }
  button { display: block; width: 100%; text-align: left; padding: 11px 12px; border-radius: 3px; font-size: 14px; color: #e6e6e6; }
  button:hover { background: #ffffff1a; color: #fff; }
  .head { padding: 10px 12px 6px; color: var(--dim); font-size: 12px; text-transform: uppercase; letter-spacing: .06em; }
  hr { border: 0; border-top: 1px solid #ffffff1a; margin: 4px 0; }
</style>
