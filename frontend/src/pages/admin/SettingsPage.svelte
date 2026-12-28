<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Branch, type Company, type Role } from '../../lib/api';
  import { loadCompany, loadWorkspace, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Modal from '../../components/Modal.svelte';

  interface Person { id: number; name: string; email: string; role: Role; branch_id: number | null; branch_name: string; is_active: boolean }
  const roles: Record<Role, string> = { owner: 'Pemilik', branch_admin: 'Admin cabang', staff: 'Karyawan' };
  const fields: { key: keyof Company; label: string; max?: number; type?: string; multiline?: boolean; rows?: number }[] = [
    { key: 'business_name', label: 'Nama usaha', max: 120 },
    { key: 'tagline', label: 'Kalimat singkat', max: 160 },
    { key: 'description', label: 'Tentang usaha', max: 1000, multiline: true, rows: 3 },
    { key: 'address', label: 'Alamat', max: 250 },
    { key: 'city', label: 'Kota', max: 100 },
    { key: 'phone', label: 'Telepon', max: 30, type: 'tel' },
    { key: 'whatsapp', label: 'Nomor WhatsApp', max: 30, type: 'tel' },
    { key: 'email', label: 'Email', max: 150, type: 'email' },
    { key: 'bank_name', label: 'Nama bank', max: 80 },
    { key: 'bank_account_number', label: 'Nomor rekening', max: 40 },
    { key: 'bank_account_holder', label: 'Atas nama', max: 120 },
    { key: 'receipt_footer', label: 'Catatan di bawah nota', max: 250, multiline: true, rows: 2 },
  ];

  let company = $state<Company>({ ...session.company! });
  let people = $state<Person[]>([]);
  let person = $state<(Omit<Person, 'branch_name'> & { password: string }) | null>(null);
  let branch = $state<Branch | null>(null);
  let busy = $state(false);

  const loadPeople = async () => { people = (await api.get<{ users: Person[] }>('/api/admin/users')).users; };
  onMount(() => { loadPeople().catch(notifyError); });

  async function run(action: () => Promise<unknown>) {
    busy = true;
    try {
      await action();
      await Promise.all([loadPeople(), loadWorkspace(), loadCompany()]);
      person = null;
      branch = null;
      notify('Tersimpan.');
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<section class="grid gap-8">
  <h1 class="text-2xl md:text-3xl">Pengaturan</h1>

  <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); run(() => api.put('/api/admin/settings', company)); }}>
    <h2 class="text-lg font-semibold">Profil usaha</h2>
    <div class="grid gap-4 sm:grid-cols-2">
      {#each fields as f (f.key)}
        {#if f.multiline}
          <label class="field sm:col-span-2">{f.label}<textarea class="input" rows={f.rows ?? 2} maxlength={f.max} bind:value={company[f.key]}></textarea></label>
        {:else}
          <label class="field">{f.label}<input class="input" type={f.type ?? 'text'} maxlength={f.max} required={f.key === 'business_name'} bind:value={company[f.key]} /></label>
        {/if}
      {/each}
    </div>
    <button class="btn btn-primary justify-self-start" disabled={busy}>Simpan profil</button>
  </form>

  <div class="grid gap-3">
    <div class="flex items-center justify-between gap-3"><h2 class="text-lg font-semibold">Cabang</h2><button class="btn" onclick={() => (branch = { id: 0, code: '', name: '', address: '', city: '', phone: '', is_main: false, is_active: true })}>Tambah cabang</button></div>
    <ul class="card divide-y divide-line">
      {#each session.branches as b (b.id)}<li class="flex items-center justify-between gap-3 px-4 py-2"><span class="min-w-0">{b.name}<span class="block text-sm text-muted">{b.code}{b.city ? ` · ${b.city}` : ''}{b.is_active ? '' : ' · nonaktif'}</span></span><button type="button" class="inline-flex min-h-11 min-w-11 items-center justify-center px-2 text-sm underline" onclick={() => (branch = { ...b })}>Ubah</button></li>{/each}
    </ul>
  </div>

  <div class="grid gap-3">
    <div class="flex items-center justify-between gap-3"><h2 class="text-lg font-semibold">Karyawan</h2><button class="btn" onclick={() => (person = { id: 0, name: '', email: '', role: 'staff', branch_id: session.branches[0]?.id ?? null, is_active: true, password: '' })}>Tambah karyawan</button></div>
    <ul class="card divide-y divide-line">
      {#each people as p (p.id)}<li class="flex items-center justify-between gap-3 px-4 py-2"><span class="min-w-0">{p.name}<span class="block text-sm text-muted">{roles[p.role]} · {p.branch_name}{p.is_active ? '' : ' · nonaktif'}</span></span><button type="button" class="inline-flex min-h-11 min-w-11 items-center justify-center px-2 text-sm underline" onclick={() => (person = { ...p, password: '' })}>Ubah</button></li>{/each}
    </ul>
  </div>

  <div class="grid gap-3">
    <h2 class="text-lg font-semibold">Cadangan data</h2>
    <p class="max-w-prose text-muted">Berisi seluruh data usaha. Simpan di tempat yang hanya bisa Anda buka.</p>
    <a class="btn justify-self-start" href="/api/admin/backup" download>Unduh cadangan</a>
  </div>
</section>

{#if branch}
  <Modal title={branch.id ? 'Ubah cabang' : 'Tambah cabang'} onClose={() => (branch = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); const b = branch!; run(() => (b.id ? api.put(`/api/admin/branches/${b.id}`, b) : api.post('/api/admin/branches', b))); }}>
      <label class="field">Nama<input class="input" required bind:value={branch.name} /></label>
      <label class="field">Kode singkat, tampil di nomor nota<input class="input uppercase" required maxlength="6" bind:value={branch.code} /></label>
      <label class="field">Alamat<input class="input" bind:value={branch.address} /></label>
      <label class="field">Kota<input class="input" bind:value={branch.city} /></label>
      <label class="field">Telepon<input class="input" type="tel" bind:value={branch.phone} /></label>
      {#if branch.id && !branch.is_main}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={branch.is_active} /> Aktif</label>{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}

{#if person}
  <Modal title={person.id ? 'Ubah karyawan' : 'Tambah karyawan'} onClose={() => (person = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); const p = person!; run(() => (p.id ? api.put(`/api/admin/users/${p.id}`, p) : api.post('/api/admin/users', p))); }}>
      <label class="field">Nama<input class="input" required bind:value={person.name} /></label>
      <label class="field">Email untuk masuk<input class="input" type="email" autocomplete="off" required bind:value={person.email} /></label>
      <label class="field">{person.id ? 'Kata sandi baru (kosongkan jika tidak diganti)' : 'Kata sandi'}<input class="input" type="password" autocomplete="new-password" minlength="8" required={!person.id} bind:value={person.password} /></label>
      <label class="field">Peran<select class="input" bind:value={person.role}>{#each Object.entries(roles) as [key, label] (key)}<option value={key}>{label}</option>{/each}</select></label>
      {#if person.role !== 'owner'}<label class="field">Cabang<select class="input" required bind:value={person.branch_id}>{#each session.branches.filter((b) => b.is_active) as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>{/if}
      {#if person.id}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={person.is_active} /> Aktif</label>{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
