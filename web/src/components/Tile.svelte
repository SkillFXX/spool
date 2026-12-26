<!-- Raccourci de l'accueil (2 colonnes en haut) : pochette + nom. -->
<script>
  import Icon from './Icon.svelte';
  let { href, title, onplay, cover } = $props();
</script>

<a class="tile" {href}>
  <div class="cv">{@render cover()}</div>
  <span class="t">{title}</span>
  {#if onplay}
    <button class="go" title="Lecture" onclick={(e) => { e.preventDefault(); e.stopPropagation(); onplay(); }}><Icon name="play" size={22} /></button>
  {/if}
</a>

<style>
  .tile { display: flex; align-items: center; gap: 12px; height: 56px; border-radius: 4px; background: #ffffff1a; overflow: hidden; font-weight: 700; padding-right: 12px; }
  .tile { transition: background-color .15s; }
  .tile:hover { background: #ffffff33; }
  .cv { width: 56px; height: 56px; flex: none; font-size: 11px; }
  .t { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .go { opacity: 0; transition: opacity .15s; width: 40px; height: 40px; border-radius: 50%; background: var(--green); color: #000; display: grid; place-items: center; }
  .tile:hover .go { opacity: 1; }
</style>
