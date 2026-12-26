<!-- Connexion, ou création du compte administrateur au tout premier lancement. -->
<script>
  import Logo from '../components/Logo.svelte';
  import { auth, login, setup } from '../lib/auth.svelte.js';

  let username = $state('');
  let password = $state('');
  let confirm = $state('');
  let error = $state('');
  let busy = $state(false);
  const first = $derived(auth.needsSetup);

  async function submit(e) {
    e.preventDefault();
    error = '';
    if (first && password !== confirm) { error = 'Les deux mots de passe ne correspondent pas.'; return; }
    busy = true;
    try { await (first ? setup : login)(username.trim(), password); }
    catch (err) { error = err.message; }
    finally { busy = false; }
  }
</script>

<div class="screen">
  <form class="card" onsubmit={submit}>
    <div class="brand"><Logo size={44} /><span>Spool</span></div>
    {#if first}
      <h1>Bienvenue</h1>
      <p class="lead">Crée le compte administrateur. Il pourra ensuite créer les comptes des autres utilisateurs. Tes playlists et titres likés existants lui seront rattachés.</p>
    {:else}
      <h1>Connexion</h1>
    {/if}

    <label>Nom d'utilisateur
      <input bind:value={username} autocomplete="username" required minlength="3" maxlength="32" />
    </label>
    <label>Mot de passe
      <input type="password" bind:value={password} autocomplete={first ? 'new-password' : 'current-password'} required minlength={first ? 8 : 1} />
    </label>
    {#if first}
      <label>Confirmer le mot de passe
        <input type="password" bind:value={confirm} autocomplete="new-password" required minlength="8" />
      </label>
      <small>3 à 32 caractères pour le nom (lettres, chiffres, . _ -), 8 caractères minimum pour le mot de passe.</small>
    {/if}

    {#if error}<div class="err" role="alert">{error}</div>{/if}
    <button class="submit" disabled={busy}>{busy ? '…' : first ? 'Créer le compte' : 'Se connecter'}</button>
  </form>
</div>

<style>
  .screen { position: fixed; inset: 0; display: grid; place-items: center; padding: 24px; background: radial-gradient(1200px 600px at 50% -10%, #12351f 0, #000 70%); overflow: auto; }
  .card { width: 100%; max-width: 420px; background: #121212; border-radius: 12px; padding: 36px 40px 40px; display: flex; flex-direction: column; gap: 16px; animation: in .25s ease-out; }
  .brand { display: flex; align-items: center; gap: 12px; margin-bottom: 4px; }
  .brand span { font-size: 28px; font-weight: 800; letter-spacing: -0.03em; }
  h1 { margin: 0; font-size: 24px; letter-spacing: -0.02em; }
  .lead { margin: 0; color: var(--dim); line-height: 1.5; }
  label { display: flex; flex-direction: column; gap: 6px; font-weight: 700; font-size: 13px; }
  input { height: 44px; padding: 0 14px; border-radius: 6px; border: 1px solid #727272; background: #1a1a1a; color: var(--text); font-size: 15px; outline: 0; transition: border-color .15s; }
  input:hover { border-color: #aaa; }
  input:focus { border-color: var(--green); }
  small { color: var(--dim); line-height: 1.4; }
  .err { color: var(--red); background: #f3727f1a; border-radius: 6px; padding: 10px 12px; }
  .submit { height: 48px; border-radius: 500px; background: var(--green); color: #000; font-weight: 800; font-size: 15px; margin-top: 8px; transition: background-color .15s, opacity .15s; }
  .submit:hover:not(:disabled) { background: #3be477; }
  .submit:disabled { opacity: .6; cursor: default; }
  @keyframes in { from { opacity: 0; } to { opacity: 1; } }
</style>
