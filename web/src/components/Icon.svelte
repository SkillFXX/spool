<!-- Icône : pleine (ICONS) ou au trait (STROKES). Les tracés sont des constantes du projet, jamais de la saisie utilisateur. -->
<script>
  import { ICONS, STROKES } from '../lib/icons.js';
  let { name, size = 24 } = $props();
</script>

{#if STROKES[name]}
  <svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{@html STROKES[name]}</svg>
{:else}
  <svg viewBox="0 0 24 24" width={size} height={size} fill="currentColor" aria-hidden="true"><path d={ICONS[name]} /></svg>
{/if}

<style>
  svg { display: block; }
</style>
