<script lang="ts">
  import { api } from '../../lib/api';
  import { formatDate, formatIDR, waLink } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { longDay, nextStep, orderMessage, requestKey, statusLabel, type DepositOutcome, type Order, type OrderItem } from '../../lib/kitchen';
  import { link } from '../../lib/router.svelte';
  import { cashAccounts, isManager, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import State from '../../components/State.svelte';

  let { id }: { id: number } = $props();
  interface Payment { id: number; date: string; amount: number; cash_name: string; voided_at: string }

  const res = resource<{ order: Order; items: OrderItem[]; payments: Payment[]; deposit_outcome: DepositOutcome | null }>(() => `/api/admin/orders/${id}`);
  let modal = $state<'pay' | 'cancel' | null>(null);
  let voiding = $state<Payment | null>(null);
  let busy = $state(false);
  let pay = $state({ amount: 0, cash_account_id: 0, request_key: '' });
  let cancel = $state({ reason: '', deposit: 'refund', cash_account_id: 0 });

  const order = $derived(res.data?.order);
  const rest = $derived(order ? order.total - order.paid : 0);

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      modal = null;
      voiding = null;
      notify(done);
      res.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
  function openPay() {
    pay = { amount: rest, cash_account_id: cashAccounts()[0]?.id ?? 0, request_key: requestKey() };
    modal = 'pay';
  }
  function openCancel() {
    cancel = { reason: '', deposit: 'refund', cash_account_id: cashAccounts()[0]?.id ?? 0 };
    modal = 'cancel';
  }
</script>

<div class="mx-auto grid max-w-3xl gap-4 grid-cols-1">
  <a class="flex min-h-11 items-center self-start text-sm font-semibold underline" href="/admin/orders" onclick={(e) => link(e, '/admin/orders')}>Semua pesanan</a>
  <State loading={!res.data && res.loading} error={res.error} onRetry={res.reload} />
  {#if order && res.data}
    <section class="card grid gap-2 p-5">
      <div class="flex flex-wrap items-start justify-between gap-2">
        <h1 class="text-2xl md:text-3xl">{order.customer_name}</h1>
        <span class={`tag ${order.status === 'baru' ? 'tag-warn' : order.status === 'dibatalkan' ? 'tag-bad' : ''}`}>{statusLabel[order.status]}</span>
      </div>
      <p class="font-semibold">{order.method === 'delivery' ? 'Diantar' : 'Diambil'} {longDay(order.due_date)}, pukul {order.due_time}</p>
      <p class="text-sm text-muted">{order.number}, {order.branch_name}, {order.source === 'public' ? 'dipesan lewat web' : 'dicatat staf'}</p>
      <p class="text-sm">WhatsApp {order.phone}{order.method === 'delivery' ? `. ${order.address}` : ''}</p>
      {#if order.note}<p class="text-sm font-semibold text-warn">{order.note}</p>{/if}
      {#if order.override_reason}<p class="text-sm text-muted">Diterima di luar aturan: {order.override_reason}</p>{/if}
      {#if order.cancel_reason}<p class="text-sm text-bad">Batal: {order.cancel_reason}</p>{/if}
      {#if order.status === 'dibatalkan' && res.data.deposit_outcome}
        {const dp = $derived(res.data.deposit_outcome)}
        <p class="rounded-control border border-line bg-canvas px-3 py-2 text-sm font-semibold text-ink">
          {#if dp.kind === 'refund'}
            DP {formatIDR(dp.amount)} dikembalikan dari {dp.account_name} pada {formatDate(dp.date)}.
          {:else}
            DP {formatIDR(dp.amount)} hangus (dicatat sebagai DP Hangus) pada {formatDate(dp.date)}.
          {/if}
        </p>
      {/if}
      <div class="mt-2 flex flex-wrap gap-2">
        {#if nextStep[order.status]}
          <button class="btn btn-primary" disabled={busy} onclick={() => run(() => api.post(`/api/admin/orders/${id}/status`, { to: nextStep[order.status]!.to }), 'Status diperbarui.')}>{nextStep[order.status]!.label}</button>
        {/if}
        <a class="btn" target="_blank" rel="noopener" href={waLink(order.phone, orderMessage({ ...order, items: res.data.items }, session.company?.business_name ?? '', res.data.deposit_outcome))}>Kirim WhatsApp</a>
        {#if order.status !== 'dibatalkan'}
          <a class="btn" target="_blank" rel="noopener" href={`/api/admin/orders/${id}/receipt.pdf`}>Cetak nota</a>
          <a class="btn" target="_blank" rel="noopener" href={`/api/admin/orders/${id}/labels.pdf`}>Cetak label</a>
        {/if}
        {#if order.status === 'baru' || order.status === 'dikonfirmasi'}<a class="btn" href={`/admin/orders/${id}/edit`} onclick={(e) => link(e, `/admin/orders/${id}/edit`)}>Ubah</a>{/if}
      </div>
    </section>

    <section class="card p-5">
      <ul class="grid gap-2">
        {#each res.data.items as item (item.id)}
          <li class="flex justify-between gap-3"><span class="min-w-0">{item.qty} x {item.name}{#if item.note}<span class="block text-sm font-semibold text-warn">{item.note}</span>{/if}</span><span class="money">{formatIDR(item.qty * item.price)}</span></li>
        {/each}
        {#if order.delivery_fee}<li class="flex justify-between"><span>Ongkir</span><span class="money">{formatIDR(order.delivery_fee)}</span></li>{/if}
        {#if order.discount}<li class="flex justify-between"><span>Diskon</span><span class="money">−{formatIDR(order.discount)}</span></li>{/if}
      </ul>
      <p class="mt-3 flex justify-between border-t border-line pt-3 text-lg font-semibold"><span>Total</span><span class="money">{formatIDR(order.total)}</span></p>
    </section>

    <section class="card grid gap-3 p-5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-xl">Pembayaran</h2>
        {#if rest > 0 && order.status !== 'dibatalkan'}<button class="btn btn-leaf" onclick={openPay}>Terima pembayaran</button>{/if}
      </div>
      {#if order.status !== 'dibatalkan'}
        <p class={`font-semibold ${rest > 0 ? 'text-bad' : 'text-good'}`}>{rest > 0 ? `Kurang ${formatIDR(rest)}${order.pay_due_date ? `, jatuh tempo ${formatDate(order.pay_due_date)}` : ''}` : 'Sudah lunas'}</p>
      {:else if res.data.deposit_outcome}
        <p class="text-sm text-muted">
          Penyelesaian DP: {res.data.deposit_outcome.kind === 'refund' ? `dikembalikan ${formatIDR(res.data.deposit_outcome.amount)} dari ${res.data.deposit_outcome.account_name}` : `hangus ${formatIDR(res.data.deposit_outcome.amount)}`} ({formatDate(res.data.deposit_outcome.date)}).
        </p>
      {/if}
      {#if res.data.payments.length === 0}<p class="text-sm text-muted">Belum ada pembayaran.</p>{/if}
      <ul class="divide-y divide-line">
        {#each res.data.payments as p (p.id)}
          <li class={`flex items-center justify-between gap-3 py-2 ${p.voided_at ? 'text-muted line-through' : ''}`}>
            <span class="text-sm">{formatDate(p.date)}, {p.cash_name}</span>
            <span class="flex items-center gap-3"><span class="money font-semibold">{formatIDR(p.amount)}</span>
              {#if isManager() && !p.voided_at && order.status !== 'dibatalkan'}<button class="min-h-11 min-w-11 px-2 text-sm underline" onclick={() => (voiding = p)}>Batalkan</button>{/if}</span>
          </li>
        {/each}
      </ul>
    </section>

    {#if order.status !== 'selesai' && order.status !== 'dibatalkan' && (isManager() || order.paid === 0)}
      <button class="min-h-11 justify-self-start text-sm font-semibold text-bad underline" onclick={openCancel}>Batalkan pesanan</button>
    {/if}
  {/if}
</div>

{#if modal === 'pay'}
  <Modal title="Terima pembayaran" onClose={() => (modal = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); run(() => api.post(`/api/admin/orders/${id}/payments`, pay), 'Pembayaran tercatat.'); }}>
      <label class="field">Nominal<MoneyInput bind:value={pay.amount} required /></label>
      <label class="field">Masuk ke<select class="input" bind:value={pay.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}

{#if modal === 'cancel' && order}
  <Modal title="Batalkan pesanan?" onClose={() => (modal = null)}>
    <form class="grid gap-4 grid-cols-1" onsubmit={(e) => { e.preventDefault(); run(() => api.post(`/api/admin/orders/${id}/status`, { to: 'dibatalkan', ...cancel }), 'Pesanan dibatalkan.'); }}>
      {#if order.status === 'diproduksi' || order.status === 'siap'}<p class="font-semibold text-bad">Masakan sudah dibuat. Bahannya dicatat sebagai kerugian dan tidak kembali ke stok.</p>{/if}
      <label class="field">Alasan<input class="input" required maxlength="200" bind:value={cancel.reason} /></label>
      {#if order.paid > 0}
        <label class="field">Uang {formatIDR(order.paid)} yang sudah dibayar
          <select class="input" bind:value={cancel.deposit}><option value="refund">Dikembalikan ke pelanggan</option><option value="keep">Hangus, jadi pendapatan</option></select>
        </label>
        {#if cancel.deposit === 'refund'}<label class="field">Dikembalikan dari<select class="input" bind:value={cancel.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>{/if}
      {/if}
      <button class="btn btn-primary" disabled={busy}>Ya, batalkan pesanan</button>
    </form>
  </Modal>
{/if}

{#if voiding}
  <Modal title="Batalkan pembayaran?" onClose={() => (voiding = null)}>
    <p class="mb-4">{formatIDR(voiding.amount)} pada {formatDate(voiding.date)}. Tagihan pelanggan bertambah lagi.</p>
    <button class="btn btn-primary w-full" disabled={busy} onclick={() => run(() => api.post(`/api/admin/payments/${voiding!.id}/void`), 'Pembayaran dibatalkan.')}>Ya, batalkan</button>
  </Modal>
{/if}
