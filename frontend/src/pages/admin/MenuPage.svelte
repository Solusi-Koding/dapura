<script lang="ts">
  import { api, query } from '../../lib/api';
  import { formatIDR } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { type Ingredient, type MenuItem } from '../../lib/kitchen';
  import { activeBranches, isManager, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Photo from '../../components/Photo.svelte';
  import State from '../../components/State.svelte';

  type Draft = Pick<MenuItem, 'name' | 'category' | 'description' | 'storage_note' | 'price' | 'min_order' | 'lead_days' | 'batch_yield' | 'labour_cost' | 'target_margin' | 'is_active' | 'recipe' | 'capacities'> & { id: number; photo: string };

  const menu = resource<{ menu: MenuItem[] }>(() => `/api/admin/menu${query({ branch_id: session.branchId })}`);
  const stock = resource<{ ingredients: Ingredient[] }>(() => '/api/admin/ingredients');
  let draft = $state<Draft | null>(null);
  let file = $state<File | null>(null);
  let preview = $state('');
  let busy = $state(false);

  $effect(() => {
    if (!file) {
      preview = '';
      return;
    }
    const url = URL.createObjectURL(file);
    preview = url;
    return () => URL.revokeObjectURL(url);
  });

  const items = $derived(menu.data?.menu ?? []);
  const ingredients = $derived(stock.data?.ingredients ?? []);
  const warnings = $derived(items.filter((i) => i.is_active && i.below_target));
  const rising = (item: MenuItem) => item.recipe.map((r) => ingredients.find((g) => g.id === r.ingredient_id)).filter((g) => g && g.prev_price && g.last_price > g.prev_price).map((g) => g!.name);

  function edit(item?: MenuItem) {
    file = null;
    draft = item
      ? JSON.parse(JSON.stringify(item))
      : { id: 0, name: '', category: '', description: '', photo: '', storage_note: '', price: 0, min_order: 1, lead_days: 1, batch_yield: 10, labour_cost: 0, target_margin: 35, is_active: true, recipe: [], capacities: {} };
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      const res = draft!.id ? await api.put<{ id: number }>(`/api/admin/menu/${draft!.id}`, draft) : await api.post<{ id: number }>('/api/admin/menu', draft);
      draft!.id = res.id;
      if (file) {
        const body = new FormData();
        body.append('photo', file);
        const up = await fetch(`/api/admin/menu/${res.id}/photo`, { method: 'POST', body, credentials: 'same-origin', headers: { Accept: 'application/json' } });
        if (!up.ok) throw new Error((await up.json().catch(() => null))?.message ?? 'Foto gagal diunggah. Pakai JPG, PNG, atau WebP maksimal 5 MB.');
      }
      draft = null;
      notify('Menu tersimpan.');
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
      menu.reload();
    }
  }
</script>

<div class="grid gap-4 grid-cols-1">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-2xl md:text-3xl">Menu & harga</h1>
    {#if isManager()}<button class="btn btn-primary" onclick={() => edit()}>Tambah menu</button>{/if}
  </div>
  {#if warnings.length > 0}
    <p class="rounded-card bg-turmeric p-4 font-semibold">Untung di bawah target: {warnings.map((w) => w.name).join(', ')}.</p>
  {/if}
  <State loading={!menu.data && menu.loading} error={menu.error} onRetry={menu.reload} empty={menu.data && items.length === 0 ? 'Belum ada menu.' : ''} />
  <ul class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
    {#each items as item (item.id)}
      <li class={`card flex h-full flex-col gap-3 p-3 ${item.is_active ? '' : 'opacity-60'}`}>
        <div class="flex gap-3">
          <Photo src={item.photo} alt={item.name} width={80} height={80} class="size-20 shrink-0 rounded-2xl" />
          <div class="min-w-0">
            <h2 class="text-lg leading-snug">{item.name}</h2>
            <p class="money font-semibold">{formatIDR(item.price)}</p>
            {#if !item.is_active}<span class="tag">Tidak dijual</span>{/if}
          </div>
        </div>
        {#if item.recipe.length === 0}
          <p class="text-sm font-semibold text-warn">Resep belum diisi, modal belum bisa dihitung.</p>
        {:else}
          <dl class="grid grid-cols-2 gap-2 text-sm">
            <div><dt class="text-muted">Modal per porsi</dt><dd class="money font-semibold">{formatIDR(item.cost)}</dd></div>
            <div><dt class="text-muted">Untung (target {item.target_margin}%)</dt><dd class={`font-semibold ${item.below_target ? 'text-bad' : 'text-good'}`}>{item.margin}%</dd></div>
          </dl>
          {#if item.below_target}
            <p class="text-sm font-semibold text-bad">Harga minimal {formatIDR(item.suggested_price)}{rising(item).length ? `. Naik harga: ${rising(item).join(', ')}` : ''}</p>
          {/if}
        {/if}
        {#if isManager()}<button class="btn mt-auto" onclick={() => edit(item)}>Ubah menu dan resep</button>{/if}
      </li>
    {/each}
  </ul>
</div>

{#if draft}
  <Modal title={draft.id ? 'Ubah menu' : 'Menu baru'} onClose={() => (draft = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={save}>
      <label class="field">Nama menu<input class="input" required maxlength="100" bind:value={draft.name} /></label>
      <div class="grid grid-cols-2 gap-3">
        <label class="field">Harga jual<MoneyInput bind:value={draft.price} required /></label>
        <label class="field">Kategori<input class="input" maxlength="60" bind:value={draft.category} /></label>
        <label class="field">Minimal pesan<input class="input" type="number" min="1" required bind:value={draft.min_order} /></label>
        <label class="field">Pesan sebelum (hari)<input class="input" type="number" min="0" max="60" required bind:value={draft.lead_days} /></label>
        <label class="field">Upah per porsi<MoneyInput bind:value={draft.labour_cost} /></label>
        <label class="field">Target untung (%)<input class="input" type="number" min="0" max="95" required bind:value={draft.target_margin} /></label>
      </div>
      <label class="field">Keterangan<textarea class="input" rows="2" maxlength="500" bind:value={draft.description}></textarea></label>
      <label class="field">Cara simpan (tercetak di label)<input class="input" maxlength="120" bind:value={draft.storage_note} /></label>
      <div class="grid gap-2">
        <span class="text-sm font-semibold text-ink">Foto (JPG, PNG, WebP, maksimal 5 MB)</span>
        <div class="flex flex-wrap items-center gap-3">
          <Photo src={preview || draft.photo} alt={draft.name || 'Preview foto menu'} width={80} height={80} class="size-20 shrink-0 rounded-2xl border border-line" />
          <div class="grid gap-1">
            <input id="menu-photo-input" class="peer sr-only" type="file" accept="image/jpeg,image/png,image/webp" onchange={(e) => (file = e.currentTarget.files?.[0] ?? null)} />
            <label for="menu-photo-input" class="btn justify-self-start peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent">
              {preview || draft.photo ? 'Ganti foto' : 'Pilih foto'}
            </label>
            <span class="text-xs text-muted">{file ? file.name : draft.photo ? 'Foto saat ini tersimpan' : 'Belum ada foto dipilih'}</span>
          </div>
        </div>
      </div>

      <fieldset class="grid gap-2">
        <legend class="mb-1 font-display text-lg font-bold">Resep</legend>
        <label class="field">Sekali masak jadi (porsi)<input class="input" type="number" min="1" required bind:value={draft.batch_yield} /></label>
        {#each draft.recipe as line, i (i)}
          {const g = $derived(ingredients.find((x) => x.id === line.ingredient_id))}
          <div class="grid grid-cols-2 gap-2 rounded-control border border-line p-2">
            <label class="field col-span-2">Bahan<select class="input" required bind:value={line.ingredient_id}><option value={0} disabled>Pilih bahan</option>{#each ingredients as x (x.id)}<option value={x.id}>{x.name}</option>{/each}</select></label>
            <label class="field">Jumlah ({g?.unit ?? '…'})<input class="input" type="number" min="1" required bind:value={line.qty} /></label>
            <label class="field">Dipakai<select class="input" bind:value={line.per_portion}><option value={false}>sekali masak</option><option value={true}>tiap porsi</option></select></label>
            <button type="button" class="col-span-2 min-h-11 text-sm underline" onclick={() => draft!.recipe.splice(i, 1)}>Hapus bahan</button>
          </div>
        {/each}
        <button type="button" class="btn" onclick={() => draft!.recipe.push({ ingredient_id: 0, qty: 1, per_portion: false })}>Tambah bahan</button>
      </fieldset>

      <fieldset class="grid grid-cols-2 gap-3">
        <legend class="mb-1 text-sm font-medium">Kapasitas per hari (0 = tanpa batas)</legend>
        {#each activeBranches() as b (b.id)}
          <label class="field">{b.name}<input class="input" type="number" min="0" value={draft.capacities[b.id] ?? 0} oninput={(e) => (draft!.capacities[b.id] = Number(e.currentTarget.value))} /></label>
        {/each}
      </fieldset>
      <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={draft.is_active} />Sedang dijual</label>
      <button class="btn btn-primary" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan menu'}</button>
    </form>
  </Modal>
{/if}
