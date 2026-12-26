<script>
  import TracksPage from '../components/TracksPage.svelte';
  import Cover from '../components/Cover.svelte';
  import Page from '../components/Page.svelte';
  import Loader from '../components/Loader.svelte';
  import { route } from '../lib/router.svelte.js';
  import { api, plural } from '../lib/api.js';

  let al = $state(null);
  let error = $state('');

  $effect(() => {
    const id = route.a;
    al = null; error = '';
    api('/albums/' + id).then((r) => (al = r)).catch((e) => (error = e.message));
  });

  const minutes = $derived(Math.round((al?.tracks || []).reduce((s, t) => s + (t.duration || 0), 0) / 60));
</script>

{#if error}
  <Page name="album"><div class="msg">Album introuvable ({error}).</div></Page>
{:else if !al}
  <Page name="album"><Loader label="Chargement de l'album…" /></Page>
{:else}
  <TracksPage kind="Album" title={al.title} tintName={al.title} list={al.tracks}
    by={al.artistId ? { name: al.artist, href: '#/artist/' + al.artistId } : null}
    meta={[al.year || '', plural(al.tracks.length, 'titre', 'titres') + (minutes ? `, ${minutes} min` : '')].filter(Boolean).join(' · ')}>
    {#snippet cover()}<Cover url={al.cover} name={al.title} iconSize={64} />{/snippet}
  </TracksPage>
{/if}

<style>
  .msg { color: var(--dim); padding: 48px 0; text-align: center; }
</style>
