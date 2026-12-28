<script lang="ts">
  import { api } from '../lib/api';
  import { formatIDR, today } from '../lib/format';
  import { requestKey, type Ingredient } from '../lib/kitchen';
  import { cashAccounts, defaultBranch } from '../lib/session.svelte';
  import { notify, notifyError } from '../lib/toast.svelte';
  import BranchSelect from './BranchSelect.svelte';
  import Modal from './Modal.svelte';
  import MoneyInput from './MoneyInput.svelte';

  interface Line { ingredient_id: number; amount: string; total: number; expiry_date: string }
  let { ingredients, initial = [], branch = 0, onClose, onSaved }: {
    ingredients: Pick<Ingredient, 'id' | 'name' | 'purchase_unit' | 'pack_size' | 'last_price'>[];
    initial?: { ingredient_id: number; amount: number; total: number }[];
    branch?: number; onClose: () => void; onSaved: () => void;
  } = $props();

  const blank = () => ({ ingredient_id: 0, amount: '', total: 0, expiry_date: '' });
  // The dialog is mounted fresh each time, so the first values are the right ones.
  // svelte-ignore state_referenced_locally
  let lines = $state<Line[]>(initial.length ? initial.map((l) => ({ ...l, amount: String(l.amount), expiry_date: '' })) : [blank()]);
  // svelte-ignore state_referenced_locally
  let form = $state({ branch_id: branch || defaultBranch(), date: today(), supplier: '', method: 'cash', cash_account_id: cashAccounts()[0]?.id ?? 0 });
  let busy = $state(false);
  const key = requestKey();
  const total = $derived(lines.reduce((sum, l) => sum + l.total, 0));
  const find = (id: number) => ingredients.find((i) => i.id === id);

  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await api.post('/api/admin/purchases', {
        ...form, request_key: key,
        items: lines.map((l) => ({ ingredient_id: l.ingredient_id, qty: Math.round(Number(l.amount.replace(',', '.')) * (find(l.ingredient_id)?.pack_size ?? 0)) || 0, total: l.total, expiry_date: l.expiry_date })),
      });
      notify('Belanja tercatat, stok bertambah.');
      onSaved();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title="Catat belanja" {onClose}>
  <form class="grid gap-4" onsubmit={save}>
    {#each lines as line, i (i)}
      <fieldset class="grid grid-cols-2 gap-2 rounded-control border border-line p-3">
        <legend class="sr-only">Bahan {i + 1}</legend>
        <label class="field col-span-2">Bahan
          <select class="input" required bind:value={line.ingredient_id} onchange={() => (line.total = 0)}>
            <option value={0} disabled>Pilih bahan</option>
            {#each ingredients as g (g.id)}<option value={g.id}>{g.name}</option>{/each}
          </select>
        </label>
        <label class="field">Jumlah ({find(line.ingredient_id)?.purchase_unit ?? 'satuan'})<input class="input" inputmode="decimal" required pattern="[0-9]+([.,][0-9]+)?" bind:value={line.amount} /></label>
        <label class="field">Harga total<MoneyInput bind:value={line.total} required /></label>
        <label class="field col-span-2">Kedaluwarsa (boleh kosong)<input class="input" type="date" bind:value={line.expiry_date} /></label>
        {#if lines.length > 1}<button type="button" class="col-span-2 min-h-11 text-sm underline" onclick={() => lines.splice(i, 1)}>Hapus baris ini</button>{/if}
      </fieldset>
    {/each}
    <button type="button" class="btn" onclick={() => lines.push(blank())}>Tambah bahan lain</button>
    <label class="field">Beli di mana<input class="input" maxlength="100" bind:value={form.supplier} /></label>
    <label class="field">Pembayaran<select class="input" bind:value={form.method}><option value="cash">Bayar langsung</option><option value="payable">Utang dulu</option></select></label>
    {#if form.method === 'cash'}<label class="field">Dibayar dari<select class="input" bind:value={form.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>{/if}
    <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={form.date} /></label>
    <BranchSelect bind:value={form.branch_id} />
    <button class="btn btn-primary" disabled={busy}>Simpan belanja {total ? formatIDR(total) : ''}</button>
  </form>
</Modal>
