<!-- L'application une fois connecté : barre du haut, bibliothèque, page, panneau « à l'écoute », lecteur. -->
<script>
  import TopBar from './components/TopBar.svelte';
  import Library from './components/Library.svelte';
  import NowPanel from './components/NowPanel.svelte';
  import LyricsView from './components/LyricsView.svelte';
  import Player from './components/Player.svelte';
  import ContextMenu from './components/ContextMenu.svelte';
  import Toast from './components/Toast.svelte';
  import Home from './pages/Home.svelte';
  import Search from './pages/Search.svelte';
  import Liked from './pages/Liked.svelte';
  import Chart from './pages/Chart.svelte';
  import Playlist from './pages/Playlist.svelte';
  import Artist from './pages/Artist.svelte';
  import Album from './pages/Album.svelte';
  import Admin from './pages/Admin.svelte';
  import Account from './pages/Account.svelte';
  import { route } from './lib/router.svelte.js';
  import { app, loadLibrary, startEvents, stopEvents, restorePlayer } from './lib/state.svelte.js';
  import { auth } from './lib/auth.svelte.js';

  loadLibrary();
  restorePlayer(auth.user.id);
  $effect(() => { startEvents(); return stopEvents; });
  // Naviguer (menu, lien, recherche) referme les paroles et montre la page demandée.
  $effect(() => { route.page; route.a; app.lyricsOpen = false; });
</script>

<TopBar />
<Library />

<main>
  <!-- {#key} : chaque page / playlist / artiste repart d'un état neuf (sauf la recherche, qui se met à jour en direct) -->
  {#key route.page + ':' + (route.page === 'search' ? '' : route.a)}
    {#if route.page === 'search'}<Search />
    {:else if route.page === 'liked'}<Liked />
    {:else if route.page === 'chart'}<Chart />
    {:else if route.page === 'playlist'}<Playlist />
    {:else if route.page === 'artist'}<Artist />
    {:else if route.page === 'album'}<Album />
    {:else if route.page === 'admin'}<Admin />
    {:else if route.page === 'account'}<Account />
    {:else}<Home />{/if}
  {/key}
</main>
{#if app.lyricsOpen}<LyricsView />{/if}

<NowPanel />
<Player />
<ContextMenu />
<Toast />

<style>
  main { grid-area: main; background: var(--panel); border-radius: 8px; overflow: auto; position: relative; }
</style>
