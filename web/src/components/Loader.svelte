<!-- Indicateur de chargement discret : un cercle qui tourne, avec un libellé optionnel. -->
<script>
  let { label = '', size = 22 } = $props();
</script>

<div class="loader" role="status"><i style:width="{size}px" style:height="{size}px"></i>{#if label}<span>{label}</span>{/if}</div>

<style>
  .loader { display: flex; align-items: center; justify-content: center; gap: 12px; padding: 48px 0; color: var(--dim); animation: appear .2s .15s both; }
  i { border-radius: 50%; border: 2px solid #ffffff2e; border-top-color: var(--green); animation: spin .8s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
  @keyframes appear { from { opacity: 0; } to { opacity: 1; } }
</style>
