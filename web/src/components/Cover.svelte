<!-- Pochette : l'image si elle existe, sinon un dégradé (avec une icône ou un libellé).
     Elle remplit son conteneur : c'est le parent qui fixe la taille et les coins. -->
<script>
  import Icon from './Icon.svelte';
  import { gradient } from '../lib/api.js';

  // fixed : dégradé imposé (ex. "Titres likés") ; label : texte sur la pochette (classements)
  let { url = '', name = '', icon = 'note', iconSize = 24, label = '', fixed = '' } = $props();

  // Image introuvable : on retombe sur le dégradé plutôt que d'afficher une image cassée.
  let broken = $state('');
</script>

{#if url && broken !== url}
  <img src={url} alt="" loading="lazy" onerror={() => (broken = url)} />
{:else}
  <div class="ph" style={fixed || gradient(name)}>
    {#if label}<span class="label">{label}</span>{:else}<Icon name={icon} size={iconSize} />{/if}
  </div>
{/if}

<style>
  img, .ph { width: 100%; height: 100%; border-radius: inherit; display: block; }
  img { object-fit: cover; background: var(--hover2); }
  .ph { background: linear-gradient(135deg, var(--c1), var(--c2)); display: grid; place-items: center; color: #ffffffcc; }
  .label { align-self: end; justify-self: start; padding: 12px; font-size: 1.4em; font-weight: 800; line-height: 1.1; color: #fff; text-align: left; }
</style>
