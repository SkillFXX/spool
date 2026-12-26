<script>
  import TracksPage from '../components/TracksPage.svelte';
  import Cover from '../components/Cover.svelte';
  import { app } from '../lib/state.svelte.js';
  import { api, plural } from '../lib/api.js';

  let list = $state([]);

  // Se recharge quand un like change (app.likedCount est mis à jour par loadLibrary).
  $effect(() => {
    app.likedCount;
    api('/liked').then((l) => (list = l)).catch(() => {});
  });
</script>

<TracksPage kind="Playlist" title="Titres likés" tintName="liked" {list} meta={plural(list.length, 'titre', 'titres')}>
  {#snippet cover()}<Cover name="liked" icon="heartFill" iconSize={104} fixed="--c1:#450af5;--c2:#c4efd9" />{/snippet}
</TracksPage>
