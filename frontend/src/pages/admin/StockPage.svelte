<script lang="ts">
  import { api, query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { addDays, formatQty, requestKey, type Ingredient } from '../../lib/kitchen';
  import { activeBranches, cashAccounts, defaultBranch, hasBranches, isManager, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Pagination from '../../components/Pagination.svelte';
  import PurchaseModal from '../../components/PurchaseModal.svelte';
  import State from '../../components/State.svelte';

  interface Purchase { id: number; number: string; date: string; supplier: string; total: number; paid: number; branch_name: string; items: string }
  interface Move { id: number; date: string; kind: string; qty: number; note: string; branch_name: string }
  const kinds: Record<string, string> = { purchase: 'Belanja', production: 'Dimasak', waste: 'Terbuang', adjust: 'Hitung ulang', transfer_out: 'Dikirim', transfer_in: 'Diterima' };

  let tab = $state<'stock' | 'purchases'>('stock');
  let lowOnly = $state(false);
  let search = $state('');
  let page = $state(1);
  let buying = $state(false);
  let selected = $state<Ingredient | null>(null);
  let editing = $state<Partial<Ingredient> | null>(null);
  let paying = $state<Purchase | null>(null);
  let moves = $state<Move[]>([]);
  let busy = $state(false);
  let action = $state({ kind: 'waste', amount: '', note: '', branch_id: 0, to_branch_id: 0, request_key: '' });
  let payAccount = $state(0);
  let payKey = $state('');

  const stock = resource<{ ingredients: Ingredient[] }>(() => `/api/admin/ingredients${query({ branch_id: session.branchId })}`);
  const purchases = resource<{ purchases: Purchase[]; meta: PageMeta }>(() => `/api/admin/purchases${query({ page, branch_id: session.branchId })}`);
  const all = $derived(stock.data?.ingredients ?? []);
  const shown = $derived(all.filter((i) => (!lowOnly || i.low) && i.name.toLowerCase().includes(search.toLowerCase())));
  const soon = addDays(today(), 7);

  function pick(i: Ingredient) {
    selected = i;
    moves = [];
    const branch = session.branchId || defaultBranch();
    action = { kind: 'waste', amount: '', note: '', branch_id: branch, to_branch_id: activeBranches().find((b) => b.id !== branch)?.id ?? 0, request_key: requestKey() };
    api.get<{ moves: Move[] }>(`/api/admin/ingredients/${i.id}/moves${query({ branch_id: session.branchId })}`).then((r) => (moves = r.moves)).catch(notifyError);
  }

  async function run(fn: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await fn();
      selected = null;
      editing = null;
      paying = null;
      notify(done);
      stock.reload();
      purchases.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  function saveAction(e: SubmitEvent) {
    e.preventDefault();
    const qty = Math.round(Number(action.amount.replace(',', '.')) * selected!.pack_size);
    run(() => api.post(`/api/admin/ingredients/${selected!.id}/${action.kind}`, { ...action, qty }), 'Stok diperbarui.');
  }

  function saveIngredient(e: SubmitEvent) {
    e.preventDefault();
    const body = { ...editing };
    run(() => (body.id ? api.put(`/api/admin/ingredients/${body.id}`, body) : api.post('/api/admin/ingredients', body)), 'Bahan tersimpan.');
  }
</script>

<div class="grid gap-4 grid-cols-1">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-2xl md:text-3xl">Bahan & stok</h1>
    <div class="flex flex-wrap gap-2">
      <button class="btn btn-primary" onclick={() => (buying = true)}>Catat belanja</button>
      {#if isManager()}<button class="btn" onclick={() => (editing = { name: '', unit: 'g', purchase_unit: 'kg', pack_size: 1000, min_stock: 0, last_price: 0, is_active: true })}>Tambah bahan</button>{/if}
    </div>
  </div>
  <div class="strip" role="group" aria-label="Tampilan">
    <button class="pill" aria-pressed={tab === 'stock'} onclick={() => (tab = 'stock')}>Stok</button>
    <button class="pill" aria-pressed={tab === 'purchases'} onclick={() => (tab = 'purchases')}>Riwayat belanja</button>
    {#if tab === 'stock'}<button class="pill" aria-pressed={lowOnly} onclick={() => (lowOnly = !lowOnly)}>Hampir habis ({all.filter((i) => i.low).length})</button>{/if}
  </div>

  {#if tab === 'stock'}
    <input class="input max-w-md" type="search" placeholder="Cari bahan" aria-label="Cari bahan" bind:value={search} />
    <State loading={!stock.data && stock.loading} error={stock.error} onRetry={stock.reload} empty={stock.data && shown.length === 0 ? 'Tidak ada bahan di daftar ini.' : ''} />
    <ul class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
      {#each shown as i (i.id)}
        <li>
          <button type="button" class="card flex h-full w-full items-start justify-between gap-3 p-4 text-left" onclick={() => pick(i)}>
            <span class="min-w-0">
              <span class="block font-semibold">{i.name}</span>
              <span class="mt-1 flex flex-wrap gap-1">
                {#if i.low}<span class="tag tag-warn">Hampir habis</span>{/if}
                {#if i.expiry && i.expiry <= soon}<span class="tag tag-bad">{i.expiry < today() ? 'Lewat' : 'Kedaluwarsa'} {formatDate(i.expiry, { day: 'numeric', month: 'short' })}</span>{/if}
                {#if i.prev_price && i.last_price > i.prev_price}<span class="tag tag-warn">Harga naik {Math.round(((i.last_price - i.prev_price) / i.prev_price) * 100)}%</span>{/if}
              </span>
            </span>
            <span class="shrink-0 font-display text-lg font-bold">{formatQty(i.stock, i)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <State loading={!purchases.data && purchases.loading} error={purchases.error} onRetry={purchases.reload} empty={purchases.data && purchases.data.purchases.length === 0 ? 'Belum ada belanja tercatat.' : ''} />
    {#if purchases.data && purchases.data.purchases.length > 0}
      <ul class="card divide-y divide-line">
        {#each purchases.data.purchases as p (p.id)}
          <li class="flex flex-wrap items-center justify-between gap-3 p-4">
            <div class="min-w-0 flex-1">
              <p class="font-semibold">{p.supplier || p.number}</p>
              <p class="text-sm text-muted">{formatDate(p.date)}{hasBranches() ? `, ${p.branch_name}` : ''}. {p.items}</p>
            </div>
            <div class="grid justify-items-end gap-1">
              <span class="money font-semibold">{formatIDR(p.total)}</span>
              {#if p.paid < p.total}
                <span class="tag tag-warn">Utang {formatIDR(p.total - p.paid)}</span>
                {#if isManager()}<button class="btn" onclick={() => { paying = p; payAccount = cashAccounts()[0]?.id ?? 0; payKey = requestKey(); }}>Bayar utang</button>{/if}
              {/if}
            </div>
          </li>
        {/each}
      </ul>
      <Pagination meta={purchases.data.meta} onChange={(n) => (page = n)} />
    {/if}
  {/if}
</div>

{#if buying}
  <PurchaseModal ingredients={all.filter((i) => i.is_active)} onClose={() => (buying = false)} onSaved={() => { buying = false; stock.reload(); purchases.reload(); }} />
{/if}

{#if selected}
  <Modal title={selected.name} onClose={() => (selected = null)}>
    <p class="mb-4">Stok tercatat <strong>{formatQty(selected.stock, selected)}</strong>{selected.stock ? `, senilai ${formatIDR(selected.value)}` : ''}.</p>
    <form class="grid gap-4 grid-cols-1" onsubmit={saveAction}>
      <label class="field">Mau apa
        <select class="input" bind:value={action.kind}>
          <option value="waste">Catat terbuang atau rusak</option>
          {#if isManager()}<option value="adjust">Hitung ulang stok</option>{#if hasBranches()}<option value="transfer">Kirim ke cabang lain</option>{/if}{/if}
        </select>
      </label>
      <BranchSelect bind:value={action.branch_id} label={action.kind === 'transfer' ? 'Dari cabang' : 'Cabang'} />
      {#if action.kind === 'transfer'}<label class="field">Ke cabang<select class="input" bind:value={action.to_branch_id}>{#each activeBranches() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>{/if}
      <label class="field">{action.kind === 'adjust' ? 'Jumlah yang ada sekarang' : 'Jumlah'} ({selected.pack_size > 1 ? selected.purchase_unit : selected.unit})<input class="input" inputmode="decimal" required pattern="[0-9]+([.,][0-9]+)?" bind:value={action.amount} /></label>
      <label class="field">Catatan<input class="input" maxlength="200" bind:value={action.note} /></label>
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
      {#if isManager()}<button type="button" class="btn" onclick={() => { editing = { ...selected! }; selected = null; }}>Ubah data bahan</button>{/if}
    </form>
    <h3 class="mb-1 mt-5 text-lg">Riwayat</h3>
    <ul class="divide-y divide-line text-sm">
      {#each moves as m (m.id)}
        <li class="flex justify-between gap-3 py-2"><span class="min-w-0">{formatDate(m.date)}, {kinds[m.kind] ?? m.kind}{m.note ? ` (${m.note})` : ''}{hasBranches() ? `, ${m.branch_name}` : ''}</span><span class="money">{m.qty > 0 ? '+' : ''}{formatQty(m.qty, selected)}</span></li>
      {:else}<li class="py-2 text-muted">Belum ada riwayat.</li>{/each}
    </ul>
  </Modal>
{/if}

{#if editing}
  <Modal title={editing.id ? 'Ubah bahan' : 'Bahan baru'} onClose={() => (editing = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={saveIngredient}>
      <label class="field">Nama<input class="input" required maxlength="80" bind:value={editing.name} /></label>
      <label class="field">Satuan di resep<select class="input" disabled={!!editing.id} bind:value={editing.unit}>{#each ['g', 'ml', 'pcs', 'butir', 'lembar'] as u (u)}<option value={u}>{u}</option>{/each}</select></label>
      <label class="field">Satuan saat beli<input class="input" required maxlength="20" bind:value={editing.purchase_unit} /></label>
      <label class="field">1 {editing.purchase_unit || 'satuan beli'} = berapa {editing.unit}<input class="input" type="number" min="1" required disabled={!!editing.id} bind:value={editing.pack_size} /></label>
      <label class="field">Ingatkan kalau stok tinggal ({editing.unit})<input class="input" type="number" min="0" required bind:value={editing.min_stock} /></label>
      {#if !editing.id}<label class="field">Harga beli per {editing.purchase_unit}<MoneyInput bind:value={editing.last_price!} /></label>{/if}
      <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={editing.is_active} />Masih dipakai</label>
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}

{#if paying}
  <Modal title="Bayar utang belanja" onClose={() => (paying = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); run(() => api.post(`/api/admin/purchases/${paying!.id}/pay`, { amount: paying!.total - paying!.paid, cash_account_id: payAccount, request_key: payKey }), 'Utang lunas.'); }}>
      <p>{paying.supplier || paying.number}: <strong>{formatIDR(paying.total - paying.paid)}</strong></p>
      <label class="field">Dibayar dari<select class="input" bind:value={payAccount}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <button class="btn btn-primary" disabled={busy}>Bayar lunas</button>
    </form>
  </Modal>
{/if}
