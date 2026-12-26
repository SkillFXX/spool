<!-- Pastille d'état du téléchargement : Télécharger (cliquable) · En attente · En téléchargement · Échec (cliquable).
     Rien n'est affiché quand le titre est prêt. -->
<script>
  import { statusOf, errorOf, downloadTrack, retryDownload } from '../lib/state.svelte.js';

  let { t } = $props();
  const s = $derived(statusOf(t));
</script>

{#if s === 'missing'}
  <button class="badge dl" title="Télécharger ce titre sur le serveur pour l'avoir sans attente" onclick={(e) => { e.stopPropagation(); downloadTrack(t); }}>Télécharger</button>
{:else if s === 'queued'}
  <span class="badge wait" title="Dans la file de téléchargement">En attente</span>
{:else if s === 'downloading'}
  <span class="badge busy" title="Téléchargement en cours"><i></i>En téléchargement</span>
{:else if s === 'failed'}
  <button class="badge err" title="{errorOf(t) || 'Téléchargement impossible'} : cliquer pour réessayer" onclick={(e) => { e.stopPropagation(); retryDownload(t); }}>Échec · Réessayer</button>
{/if}

<style>
  .badge { display: inline-flex; align-items: center; gap: 5px; flex: none; height: 20px; padding: 0 8px; border-radius: 500px; font-size: 11px; font-weight: 600; line-height: 1; white-space: nowrap; letter-spacing: .01em; }
  button.badge { transition: background-color .15s; }
  .dl { color: #8ab4f8; background: #8ab4f81f; }
  button.dl:hover { background: #8ab4f838; }
  .wait { color: #f5b73d; background: #f5b73d1f; }
  .busy { color: var(--green); background: #1ed7601f; }
  .err { color: var(--red); background: #f3727f1f; }
  button.err:hover { background: #f3727f38; }
  i { width: 9px; height: 9px; border-radius: 50%; border: 1.5px solid #1ed76040; border-top-color: var(--green); animation: spin .8s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
