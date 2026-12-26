<script>
  import { untrack } from 'svelte';
  import Icon from './Icon.svelte';
  import Logo from './Logo.svelte';
  import { route, go } from '../lib/router.svelte.js';
  import { auth, logout } from '../lib/auth.svelte.js';
  import { openMenu } from '../lib/menu.svelte.js';

  let q = $state('');
  let timer;

  // La barre reflète la recherche affichée. `untrack` : on ne réagit qu'au changement de page,
  // pas à chaque lettre tapée (sinon la saisie serait écrasée).
  $effect(() => {
    const { page, a } = route;
    untrack(() => {
      if (page === 'search') { if (q.trim() !== a) q = a; } else q = '';
    });
  });

  // Résultats en direct : on attend 0,28 s sans frappe avant de chercher.
  function onInput() {
    clearTimeout(timer);
    timer = setTimeout(() => go('#/search/' + encodeURIComponent(q.trim())), 280);
  }
  function onFocus() {
    if (route.page !== 'search') go('#/search/' + encodeURIComponent(q.trim()));
  }

  function accountMenu(e) {
    openMenu(e, [
      { head: auth.user.username + (auth.user.role === 'admin' ? ' · administrateur' : '') },
      { label: 'Compte', fn: () => go('#/account') },
      auth.user.role === 'admin' && { label: 'Administration', fn: () => go('#/admin') },
      { sep: true },
      { label: 'Se déconnecter', fn: logout },
    ]);
  }
</script>

<header>
  <a class="logo" href="#/home" aria-label="Spool"><Logo size={36} /></a>
  <div class="center">
    <a class={["round", route.page === 'home' && "on"]} href="#/home" title="Accueil"><Icon name="home" /></a>
    <label class="search">
      <Icon name="search" size={22} />
      <input bind:value={q} oninput={onInput} onfocus={onFocus} placeholder="Que souhaitez-vous écouter ?" autocomplete="off" spellcheck="false" />
    </label>
  </div>
  <div class="right">
    {#if auth.user}
      <button class="avatar" title={auth.user.username} onclick={accountMenu}>{auth.user.username.slice(0, 1).toUpperCase()}</button>
    {/if}
  </div>
</header>

<style>
  header { grid-area: top; display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; padding: 0 8px; }
  .logo { margin-left: 8px; width: 36px; height: 36px; display: block; }
  .center { display: flex; gap: 8px; align-items: center; }
  .round { width: 48px; height: 48px; border-radius: 50%; background: var(--hover); display: grid; place-items: center; color: var(--dim); cursor: pointer; transition: background-color .15s, color .15s; }
  .round:hover, .round.on { background: var(--hover2); color: var(--text); }
  .search { display: flex; align-items: center; gap: 10px; height: 48px; width: min(472px, 38vw); padding: 0 14px; border-radius: 500px; background: var(--hover); color: var(--dim); border: 2px solid transparent; transition: background-color .15s, border-color .15s; }
  .search:hover { background: var(--hover2); }
  .search:focus-within { border-color: var(--text); background: var(--hover2); color: var(--text); }
  input { flex: 1; min-width: 0; background: none; border: 0; outline: 0; color: var(--text); font-size: 15px; }
  input::placeholder { color: var(--dim); }
  .right { display: flex; justify-content: flex-end; padding-right: 8px; }
  .avatar { width: 40px; height: 40px; border-radius: 50%; background: var(--green); color: #000; font-weight: 800; font-size: 16px; display: grid; place-items: center; transition: background-color .15s; }
  .avatar:hover { background: #3be477; }
</style>
