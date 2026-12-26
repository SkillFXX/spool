<script>
  import { app } from '../lib/state.svelte.js';
</script>

{#if app.message}<div class="toast">{app.message}</div>{/if}

<style>
  .toast { position: fixed; left: 50%; bottom: 100px; transform: translateX(-50%); background: #fff; color: #000; padding: 12px 20px; border-radius: 6px; font-weight: 600; z-index: 60; box-shadow: 0 8px 24px #00000080; }
</style>
