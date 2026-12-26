<script>
  import TracksPage from '../components/TracksPage.svelte';
  import Cover from '../components/Cover.svelte';
  import Page from '../components/Page.svelte';
  import Loader from '../components/Loader.svelte';
  import { route } from '../lib/router.svelte.js';
  import { loadLibrary, toast } from '../lib/state.svelte.js';
  import { api, plural, shortName } from '../lib/api.js';

  let list = $state(null);
  let name = $state('Classement');

  $effect(() => {
    const id = route.a;
    list = null;
    Promise.all([api('/chart?id=' + encodeURIComponent(id)), api('/charts')])
      .then(([l, charts]) => { name = charts.find((c) => c.id === id)?.name || 'Classement'; list = l; })
      .catch((e) => { toast('Classement indisponible : ' + e.message); list = []; });
  });

  async function save() {
    await api('/chart/save?id=' + encodeURIComponent(route.a), { method: 'POST' });
    await loadLibrary();
    toast('Ajouté à ta bibliothèque, téléchargement en cours');
  }
</script>

{#if list === null}
  <Page name={route.a}><Loader /></Page>
{:else}
  <TracksPage kind="Classement" title={shortName(name)} tintName={name} {list} meta="{name.split(' — ')[0]} · {plural(list.length, 'titre', 'titres')}">
    {#snippet cover()}<Cover {name} label={shortName(name)} />{/snippet}
    {#snippet extra()}<button class="chip" onclick={save}>Ajouter à la bibliothèque</button>{/snippet}
  </TracksPage>
{/if}

<style>
  .msg { color: var(--dim); padding: 48px 0; text-align: center; }
  .chip { border: 1px solid #ffffff4d; border-radius: 500px; padding: 6px 16px; font-weight: 700; }
  .chip { transition: border-color .15s; }
  .chip:hover { border-color: #fff; }
</style>
