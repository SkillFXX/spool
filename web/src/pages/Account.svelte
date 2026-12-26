<!-- Mon compte : changer de mot de passe, se déconnecter. -->
<script>
  import Page from '../components/Page.svelte';
  import { auth, logout } from '../lib/auth.svelte.js';
  import { api } from '../lib/api.js';
  import { toast } from '../lib/state.svelte.js';

  let current = $state('');
  let next = $state('');
  let again = $state('');
  let error = $state('');
  let busy = $state(false);

  async function change(e) {
    e.preventDefault();
    error = '';
    if (next !== again) { error = 'Les deux nouveaux mots de passe ne correspondent pas.'; return; }
    busy = true;
    try {
      await api('/auth/password', { method: 'POST', body: { current, new: next } });
      current = next = again = '';
      toast('Mot de passe modifié. Tes autres appareils sont déconnectés.');
    } catch (err) { error = err.message; }
    finally { busy = false; }
  }
</script>

<Page name={auth.user.username}>
  <div class="wrap">
    <div class="who">
      <div class="avatar">{auth.user.username.slice(0, 1).toUpperCase()}</div>
      <div><h1>{auth.user.username}</h1><span>{auth.user.role === 'admin' ? 'Administrateur' : 'Utilisateur'}</span></div>
    </div>

    <form onsubmit={change}>
      <h2>Changer le mot de passe</h2>
      <label>Mot de passe actuel<input type="password" bind:value={current} autocomplete="current-password" required /></label>
      <label>Nouveau mot de passe<input type="password" bind:value={next} autocomplete="new-password" required minlength="8" /></label>
      <label>Confirmer<input type="password" bind:value={again} autocomplete="new-password" required minlength="8" /></label>
      {#if error}<div class="err" role="alert">{error}</div>{/if}
      <button class="primary" disabled={busy}>Enregistrer</button>
    </form>

    <button class="out" onclick={logout}>Se déconnecter</button>
  </div>
</Page>

<style>
  .wrap { max-width: 460px; display: flex; flex-direction: column; gap: 28px; padding-top: 16px; }
  .who { display: flex; align-items: center; gap: 20px; }
  .avatar { width: 84px; height: 84px; border-radius: 50%; background: var(--green); color: #000; font-weight: 800; font-size: 38px; display: grid; place-items: center; }
  h1 { margin: 0; font-size: 36px; letter-spacing: -0.03em; }
  .who span { color: var(--dim); }
  form { display: flex; flex-direction: column; gap: 14px; }
  h2 { margin: 0; font-size: 20px; }
  label { display: flex; flex-direction: column; gap: 6px; font-weight: 700; font-size: 13px; }
  input { height: 42px; padding: 0 14px; border-radius: 6px; border: 1px solid #727272; background: #1a1a1a; color: var(--text); font-size: 15px; outline: 0; transition: border-color .15s; }
  input:focus { border-color: var(--green); }
  .err { color: var(--red); background: #f3727f1a; border-radius: 6px; padding: 10px 12px; }
  .primary { align-self: flex-start; height: 44px; padding: 0 28px; border-radius: 500px; background: var(--green); color: #000; font-weight: 800; transition: background-color .15s; }
  .primary:hover:not(:disabled) { background: #3be477; }
  .out { align-self: flex-start; border: 1px solid #ffffff4d; border-radius: 500px; height: 40px; padding: 0 22px; font-weight: 700; transition: border-color .15s; }
  .out:hover { border-color: #fff; }
</style>
