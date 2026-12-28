<script lang="ts">
  import { UtensilsCrossed } from '@lucide/svelte';
  import { login, session } from '../../lib/session.svelte';
  import { link, navigate } from '../../lib/router.svelte';

  let email = $state('');
  let password = $state('');
  let busy = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await login(email, password);
      navigate('/admin', true);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Gagal masuk.';
    } finally {
      busy = false;
    }
  }
</script>

<main class="grid min-h-dvh bg-canvas md:grid-cols-[minmax(0,1.08fr)_minmax(0,1fr)]">
  <div class="relative overflow-hidden bg-leaf">
    <img
      src="/photos/dapur.webp"
      alt="Dapur rumahan menyiapkan pesanan nasi box dengan kemasan kraft"
      width="1344"
      height="768"
      fetchpriority="high"
      class="h-44 w-full object-cover md:h-dvh"
    />
    <div class="absolute inset-0 bg-gradient-to-t from-[#1a3824]/82 via-[#1a3824]/25 to-transparent"></div>
    <div class="absolute inset-x-0 bottom-0 p-5 text-white md:p-10">
      <div class="flex items-center gap-2.5">
        <span class="grid size-9 place-items-center rounded-full bg-white/20 text-white">
          <UtensilsCrossed class="size-4" aria-hidden="true" />
        </span>
        <strong class="font-display text-xl font-semibold">{session.company?.business_name ?? 'Dapura'}</strong>
      </div>
      <p class="mt-2 hidden max-w-sm text-sm text-white/85 md:block">
        Jadwal masak harian, daftar belanja otomatis dari resep, stok bahan per dapur, tagihan, dan pembukuan usaha.
      </p>
    </div>
  </div>

  <div class="grid content-start justify-items-center p-6 md:content-center md:p-12">
    <form class="card grid w-full max-w-sm gap-4 p-6 sm:p-8" onsubmit={submit}>
      <div>
        <p class="text-xs font-semibold tracking-wide text-leaf uppercase">Meja kerja dapur</p>
        <h1 class="mt-1 text-3xl font-semibold text-ink">Masuk ke {session.company?.business_name ?? 'dapur'}</h1>
      </div>
      <label class="field">Email<input class="input" type="email" autocomplete="username" required bind:value={email} /></label>
      <label class="field">Kata sandi<input class="input" type="password" autocomplete="current-password" required bind:value={password} /></label>
      {#if error}<p class="rounded-control bg-[#faeae4] px-3 py-2 text-sm font-semibold text-bad" role="alert">{error}</p>{/if}
      <button class="btn btn-primary w-full" disabled={busy}>{busy ? 'Memeriksa…' : 'Masuk'}</button>
      {#if session.demo}
        <button type="button" class="btn w-full" onclick={() => { email = 'owner@dapura.test'; password = 'umkm2026'; }}>Isi akun demo</button>
      {/if}
      <a class="flex min-h-11 items-center justify-center text-sm font-medium text-muted underline underline-offset-4 hover:text-ink" href="/" onclick={(e) => link(e, '/')}>Kembali ke halaman depan</a>
    </form>
  </div>
</main>
