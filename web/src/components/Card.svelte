<!-- Carte d'étagère : pochette (snippet), titre, sous-titre, bouton lecture au survol (si onplay).
     round : pochette ronde, pour les artistes. -->
<script>
  import Icon from './Icon.svelte';

  let { title, sub = '', why = '', round = false, onopen, onplay = null, cover } = $props();
</script>

<div class={["card", round && "round"]} role="button" tabindex="0" onclick={onopen} onkeydown={(e) => e.key === 'Enter' && onopen()}>
  <div class="cvw">
    <div class="cv">{@render cover()}</div>
    {#if onplay}<button class="go" title="Lecture" onclick={(e) => { e.stopPropagation(); onplay(); }}><Icon name="play" size={24} /></button>{/if}
  </div>
  <div class="nm" title={title}>{title}</div>
  {#if sub}<div class="sb">{sub}</div>{/if}
  {#if why}<div class="why">{why}</div>{/if}
</div>

<style>
  .card { padding: 12px; border-radius: 8px; cursor: pointer; min-width: 0; transition: background-color .15s; outline: 0; }
  .card:hover, .card:focus-visible { background: var(--hover); }
  .cvw { position: relative; margin-bottom: 12px; }
  .cv { width: 100%; aspect-ratio: 1; border-radius: 6px; overflow: hidden; box-shadow: 0 8px 24px #00000080; font-size: 15px; }
  .round .cv { border-radius: 50%; }
  .round { text-align: left; }
  .nm { font-weight: 700; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sb { color: var(--dim); font-size: 13px; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
  .why { color: var(--dim); font-size: 12px; margin-top: 2px; }
  .go { position: absolute; right: 8px; bottom: 8px; width: 48px; height: 48px; border-radius: 50%; background: var(--green); color: #000; display: grid; place-items: center; opacity: 0; transition: opacity .15s, background-color .15s; box-shadow: 0 8px 8px #0000004d; }
  .card:hover .go, .go:focus-visible { opacity: 1; }
  .go:hover { background: #3be477; }
</style>
