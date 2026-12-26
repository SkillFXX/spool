<!-- Fond de page avec dégradé de couleur en haut, comme Spotify. -->
<script>
  import { tint } from '../lib/api.js';
  let { name = 'home', children } = $props();
</script>

<div class="page" style:--tint={tint(name)}>{@render children()}</div>

<style>
  .page { min-height: 100%; padding: 24px 24px 40px; animation: page-in .2s ease-out; background: linear-gradient(180deg, var(--tint, #1d1d3a) 0, var(--panel) 340px); }
  @keyframes page-in { from { opacity: 0; } to { opacity: 1; } }
</style>
