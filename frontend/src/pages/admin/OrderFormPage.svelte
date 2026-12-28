<script lang="ts">
  import { api, query } from '../../lib/api';
  import { formatIDR, today } from '../../lib/format';
  import { addDays, dayName, dayMonth, requestKey, type MenuItem, type Order, type OrderItem } from '../../lib/kitchen';
  import { navigate } from '../../lib/router.svelte';
  import { cashAccounts, defaultBranch, isOwner } from '../../lib/session.svelte';
  import { notify } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Photo from '../../components/Photo.svelte';
  import State from '../../components/State.svelte';
  import Stepper from '../../components/Stepper.svelte';

  let { id = 0 }: { id?: number } = $props();

  let form = $state({ branch_id: defaultBranch(), customer_name: '', phone: '', method: 'pickup', due_date: addDays(today(), 1), due_time: '10:00', address: '', note: '', delivery_fee: 0, discount: 0, down_payment: 0, cash_account_id: cashAccounts()[0]?.id ?? 0, override_reason: '' });
  let cart = $state<Record<number, number>>({});
  let notes = $state<Record<number, string>>({});
  let menu = $state<MenuItem[]>([]);
  let left = $state<Record<number, number | null>>({});
  let customers = $state<{ name: string; phone: string; address: string }[]>([]);
  let loading = $state(true);
  let loadError = $state('');
  let error = $state('');
  let busy = $state(false);
  const key = requestKey();

  async function load() {
    loading = true;
    loadError = '';
    try {
      const [m, recent] = await Promise.all([
        api.get<{ menu: MenuItem[] }>('/api/admin/menu'),
        api.get<{ orders: Order[] }>('/api/admin/orders?per_page=100'),
      ]);
      menu = m.menu.filter((i) => i.is_active);
      customers = [...new Map(recent.orders.map((o) => [o.customer_name, { name: o.customer_name, phone: o.phone, address: o.address }])).values()];
      if (id) {
        const res = await api.get<{ order: Order; items: OrderItem[] }>(`/api/admin/orders/${id}`);
        const o = res.order;
        form = { ...form, branch_id: o.branch_id, customer_name: o.customer_name, phone: o.phone, method: o.method, due_date: o.due_date, due_time: o.due_time, address: o.address, note: o.note, delivery_fee: o.delivery_fee, discount: o.discount, override_reason: o.override_reason };
        // The agreed price stays, and a dish that has since been taken off the menu can still be edited.
        const kept = new Map(res.items.map((i) => [i.menu_id, i.price]));
        menu = m.menu.filter((i) => i.is_active || kept.has(i.id)).map((i) => ({ ...i, price: kept.get(i.id) ?? i.price }));
        for (const item of res.items) {
          cart[item.menu_id] = item.qty;
          notes[item.menu_id] = item.note;
        }
      }
    } catch (err) {
      loadError = (err as Error).message;
    } finally {
      loading = false;
    }
  }
  load();

  $effect(() => {
    const branch = form.branch_id;
    const due = form.due_date;
    if (!branch || !due) {
      left = {};
      return;
    }
    let current = true;
    api.get<{ menu: { id: number; left?: number | null }[] }>(`/api/admin/menu${query({ date: due, branch_id: branch, except_order_id: id || undefined })}`)
      .then((res) => current && (left = Object.fromEntries(res.menu.map((i) => [i.id, i.left ?? null]))))
      .catch(() => current && (left = {}));
    return () => { current = false; };
  });

  const chosen = $derived(menu.filter((i) => cart[i.id] > 0));
  const subtotal = $derived(chosen.reduce((sum, i) => sum + i.price * cart[i.id], 0));
  const total = $derived(subtotal + (form.method === 'delivery' ? form.delivery_fee : 0) - form.discount);

  function pickCustomer(name: string) {
    const found = customers.find((c) => c.name === name);
    if (!found) return;
    if (!form.phone) form.phone = found.phone;
    if (!form.address) form.address = found.address;
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (chosen.length === 0) {
      error = 'Pilih minimal satu menu.';
      return;
    }
    busy = true;
    const body = { ...form, request_key: key, items: chosen.map((i) => ({ menu_id: i.id, qty: cart[i.id], note: notes[i.id] ?? '' })) };
    try {
      if (id) {
        await api.put(`/api/admin/orders/${id}`, body);
        notify('Perubahan tersimpan.');
        navigate(`/admin/orders/${id}`);
      } else {
        const res = await api.post<{ id: number; number: string }>('/api/admin/orders', body);
        notify(`Pesanan ${res.number} tersimpan.`);
        navigate(`/admin/orders/${res.id}`);
      }
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

<form class="grid gap-4 grid-cols-1" onsubmit={submit}>
  <h1 class="text-2xl md:text-3xl">{id ? 'Ubah pesanan' : 'Pesanan baru'}</h1>
  <State {loading} error={loadError} onRetry={load} />
  {#if !loading && !loadError}
    <div class="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_24rem] lg:items-start">
      <div class="grid min-w-0 gap-4">
        <section class="card grid gap-3 p-4" aria-label="Waktu">
          <div class="strip" role="group" aria-label="Tanggal cepat">
            {#each [0, 1, 2, 3, 4] as n (n)}
              {const d = $derived(addDays(today(), n))}
              <button type="button" class="pill" aria-pressed={form.due_date === d} onclick={() => (form.due_date = d)}>{n < 2 ? dayName(d) : `${dayName(d)} ${dayMonth(d)}`}</button>
            {/each}
          </div>
          <div class="grid grid-cols-2 gap-3">
            <label class="field">Tanggal<input class="input" type="date" required bind:value={form.due_date} /></label>
            <label class="field">Jam<input class="input" type="time" required bind:value={form.due_time} /></label>
          </div>
          {#if !id}<BranchSelect bind:value={form.branch_id} />{/if}
        </section>

        <section class="card p-4" aria-labelledby="pilih">
          <h2 id="pilih" class="mb-3 text-lg">Menu</h2>
          {#if menu.length === 0}<p class="text-muted">Belum ada menu aktif. Tambahkan dulu di halaman Menu.</p>{/if}
          <ul class="grid gap-3 sm:grid-cols-2">
            {#each menu as item (item.id)}
              <li class="grid grid-cols-[4rem_minmax(0,1fr)] gap-x-3 gap-y-2">
                <Photo src={item.photo} alt={item.name} width={64} height={64} class="size-16 rounded-2xl" />
                <div>
                  <p class="font-semibold leading-snug">{item.name}</p>
                  <p class="text-sm text-muted"><span class="money">{formatIDR(item.price)}</span>{left[item.id] != null ? `, sisa ${left[item.id]}` : ''}</p>
                </div>
                <div class="col-span-2"><Stepper qty={cart[item.id] ?? 0} min={item.min_order} label={item.name} onChange={(q) => (cart[item.id] = q)} /></div>
                {#if cart[item.id] > 0}<input class="input col-span-2 text-sm" placeholder="Catatan untuk menu ini" aria-label={`Catatan ${item.name}`} maxlength="200" bind:value={notes[item.id]} />{/if}
              </li>
            {/each}
          </ul>
        </section>
      </div>

      <div class="contents lg:grid lg:gap-4">
        <section class="card grid gap-3 p-4" aria-label="Pemesan">
          <label class="field">Nama pemesan<input class="input" required maxlength="80" list="pelanggan" autocomplete="off" bind:value={form.customer_name} oninput={(e) => pickCustomer(e.currentTarget.value)} /></label>
          <datalist id="pelanggan">{#each customers as c (c.name)}<option value={c.name}></option>{/each}</datalist>
          <label class="field">Nomor WhatsApp<input class="input" type="tel" required maxlength="20" bind:value={form.phone} /></label>
          <div class="grid grid-cols-2 gap-2" role="group" aria-label="Penerimaan">
            <button type="button" class="pill" aria-pressed={form.method === 'pickup'} onclick={() => (form.method = 'pickup')}>Diambil</button>
            <button type="button" class="pill" aria-pressed={form.method === 'delivery'} onclick={() => (form.method = 'delivery')}>Diantar</button>
          </div>
          {#if form.method === 'delivery'}
            <label class="field">Alamat<textarea class="input" rows="2" required maxlength="300" bind:value={form.address}></textarea></label>
            <label class="field">Ongkir<MoneyInput bind:value={form.delivery_fee} /></label>
          {/if}
          <label class="field">Catatan pesanan<input class="input" maxlength="500" bind:value={form.note} /></label>
          <label class="field">Diskon<MoneyInput bind:value={form.discount} /></label>
          {#if !id}
            <label class="field">Uang muka (DP)<MoneyInput bind:value={form.down_payment} /></label>
            <div class="flex gap-2">
              <button type="button" class="btn flex-1" onclick={() => (form.down_payment = Math.round(total / 2))}>DP separuh</button>
              <button type="button" class="btn flex-1" onclick={() => (form.down_payment = total)}>Lunas</button>
            </div>
            {#if form.down_payment > 0}<label class="field">Masuk ke<select class="input" bind:value={form.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>{/if}
          {/if}
        </section>

        <section class="card sticky bottom-17 grid gap-3 p-4 lg:bottom-3">
          <p class="flex items-baseline justify-between"><span class="font-semibold">Total</span><span class="money font-display text-2xl font-bold">{formatIDR(total)}</span></p>
          {#if error}<p class="text-sm font-semibold text-bad" role="alert">{error}</p>{/if}
          {#if error && isOwner() && /hari sebelumnya|Kapasitas|minimal \d/.test(error)}
            <label class="field">Tetap terima? Tulis alasannya<input class="input" maxlength="200" bind:value={form.override_reason} /></label>
          {/if}
          <button class="btn btn-primary" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan pesanan'}</button>
        </section>
      </div>
    </div>
  {/if}
</form>
