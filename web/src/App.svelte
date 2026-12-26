<script>
  import Login from './pages/Login.svelte';
  import Loader from './components/Loader.svelte';
  import Shell from './Shell.svelte';
  import { auth, refreshAuth } from './lib/auth.svelte.js';

  refreshAuth();
</script>

{#if !auth.ready}
  <div class="boot"><Loader /></div>
{:else if !auth.user}
  <Login />
{:else}
  <!-- {#key} : un autre compte = une interface neuve -->
  {#key auth.user.id}<Shell />{/key}
{/if}

<style>
  .boot { position: fixed; inset: 0; display: grid; place-items: center; }
</style>
