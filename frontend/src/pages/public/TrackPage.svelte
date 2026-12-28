<script lang="ts">
  import './public.css';
  import { Check, Copy, MessageCircle, UtensilsCrossed } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatIDR, waLink } from '../../lib/format';
  import { longDay, statusLabel, type Status } from '../../lib/kitchen';
  import { link } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { notify } from '../../lib/toast.svelte';
  import { loadSite, site, siteStyle } from '../../site/state.svelte';
  import State from '../../components/State.svelte';

  let { token }: { token: string } = $props();
  loadSite();
  interface Tracked {
    number: string; status: Status; method: string; due_date: string; due_time: string;
    items: { name: string; qty: number; price: number }[];
    delivery_fee: number; discount: number; total: number; paid: number; remaining: number;
    bank: { name: string; number: string; holder: string };
  }

  let order = $state<Tracked | null>(null);
  let error = $state('');
  let copied = $state(false);

  $effect(() => {
    const t = token;
    let current = true;
    order = null;
    error = '';
    api.get<Tracked>(`/api/public/orders/${encodeURIComponent(t)}`)
      .then((res) => current && (order = res))
      .catch((err) => current && (error = err.status === 404 ? 'Pesanan tidak ditemukan. Periksa lagi tautannya.' : err.message));
    return () => { current = false; };
  });

  const steps: Status[] = ['baru', 'dikonfirmasi', 'diproduksi', 'siap', 'selesai'];
  const stepLabel: Record<Status, string> = {
    baru: 'Masuk', dikonfirmasi: 'Konfirm', diproduksi: 'Dimasak', siap: 'Siap', selesai: 'Selesai', dibatalkan: 'Batal',
  };
  const company = $derived(session.company);

  async function copyAccount(num: string) {
    try {
      await navigator.clipboard.writeText(num);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      notify('Salin manual nomor rekening di layar.', true);
    }
  }
</script>

<div class="site pub-dapura" style={siteStyle()} data-button={site.doc?.theme.button}>
  <header class="dp-header">
    <div class="mx-auto flex max-w-xl items-center justify-between gap-4 px-5 py-3">
      <a href="/" onclick={(e) => link(e, '/')} class="flex min-h-11 items-center gap-2.5">
        <span class="grid size-8 place-items-center rounded-full bg-[var(--dp-second)] text-[var(--dp-second-soft)]">
          <UtensilsCrossed class="size-3.5" aria-hidden="true" />
        </span>
        <span class="dp-serif text-lg font-semibold text-[var(--dp-ink)]">{site.doc?.header.brand || company?.business_name || 'Dapura'}</span>
      </a>
      <a href="/" onclick={(e) => link(e, '/')} class="inline-flex min-h-11 items-center px-2 text-sm font-medium text-[var(--dp-muted)] hover:text-[var(--dp-ink)]">Lihat menu</a>
    </div>
  </header>

  <main class="mx-auto grid max-w-xl gap-5 px-5 py-8">
    {#if error}
      <div class="rounded-[var(--s-radius,1.75rem)] border border-[var(--dp-line)] bg-[var(--dp-surface)] p-6 text-center shadow-sm" role="alert">
        <p class="font-semibold text-[var(--dp-ink)]">{error}</p>
        <div class="mt-4 flex flex-wrap justify-center gap-2">
          <a href="/" onclick={(e) => link(e, '/')} class="dp-btn dp-btn-soft">Kembali ke menu</a>
          {#if company?.whatsapp}
            <a class="dp-btn dp-btn-primary" target="_blank" rel="noopener" href={waLink(company.whatsapp, `Halo ${company.business_name}, saya mau cek status pesanan.`)}>
              <MessageCircle class="size-4" aria-hidden="true" />
              Tanya WhatsApp
            </a>
          {/if}
        </div>
      </div>
    {:else}
      <State loading={!order} />
    {/if}
    {#if order}
      <section class="rounded-[var(--s-radius,1.75rem)] border border-[var(--dp-line)] bg-[var(--dp-surface)] p-5 shadow-sm sm:p-6">
        <p class="text-xs font-semibold tracking-wider text-[var(--dp-muted)] uppercase">Nota {order.number}</p>
        <h1 class="mt-1 text-3xl font-semibold text-[var(--dp-ink)]">{statusLabel[order.status]}</h1>
        <p class="mt-1 text-sm text-[var(--dp-muted)]">{order.method === 'delivery' ? 'Diantar' : 'Diambil'} {longDay(order.due_date)}, pukul {order.due_time}</p>
        {#if order.status !== 'dibatalkan'}
          <ol class="mt-5 grid grid-cols-5 gap-1.5" aria-label="Tahapan pesanan">
            {#each steps as s, i (s)}
              {const done = $derived(i <= steps.indexOf(order.status))}
              <li class="space-y-1.5 text-center">
                <span class={`block h-2 rounded-full ${done ? 'bg-[var(--dp-second)]' : 'bg-[var(--dp-line)]'}`}></span>
                <span class={`block text-xs font-semibold leading-tight ${done ? 'text-[var(--dp-second)]' : 'text-[var(--dp-muted)]'}`}>{stepLabel[s]}</span>
              </li>
            {/each}
          </ol>
        {/if}
        {#if order.status === 'baru'}
          <p class="mt-4 rounded-xl bg-[var(--dp-kunyit-soft)] px-3.5 py-2.5 text-sm text-[var(--dp-ink)]">Pesanan sudah masuk. Dapur kami akan menghubungi Anda lewat WhatsApp untuk konfirmasi.</p>
        {/if}
      </section>

      <section class="rounded-[var(--s-radius,1.75rem)] border border-[var(--dp-line)] bg-[var(--dp-surface)] p-6 shadow-sm">
        <h2 class="text-xl font-semibold text-[var(--dp-ink)]">Rincian pesanan</h2>
        <ul class="mt-4 space-y-2.5 text-sm">
          {#each order.items as item, i (i)}
            <li class="flex justify-between gap-3"><span>{item.qty} × {item.name}</span><span class="font-medium">{formatIDR(item.qty * item.price)}</span></li>
          {/each}
          {#if order.delivery_fee}<li class="flex justify-between text-[var(--dp-muted)]"><span>Ongkos kirim</span><span>{formatIDR(order.delivery_fee)}</span></li>{/if}
          {#if order.discount}<li class="flex justify-between text-[var(--dp-second)]"><span>Diskon</span><span>−{formatIDR(order.discount)}</span></li>{/if}
        </ul>
        <dl class="mt-4 space-y-1.5 border-t border-[var(--dp-line)] pt-4 text-sm">
          <div class="flex justify-between"><dt class="text-[var(--dp-muted)]">Total</dt><dd class="font-semibold">{formatIDR(order.total)}</dd></div>
          <div class="flex justify-between"><dt class="text-[var(--dp-muted)]">Sudah dibayar</dt><dd>{formatIDR(order.paid)}</dd></div>
          {#if order.status !== 'dibatalkan'}
            <div class="flex items-baseline justify-between border-t border-[var(--dp-line)] pt-2.5">
              <dt class="font-semibold">Sisa bayar</dt>
              <dd class="dp-serif text-2xl font-semibold text-[var(--dp-accent)]">{formatIDR(order.remaining)}</dd>
            </div>
          {/if}
        </dl>
      </section>

      {#if order.remaining > 0 && order.status !== 'dibatalkan' && order.bank.number}
        <section class="rounded-[var(--s-radius,1.75rem)] border border-[var(--dp-line)] bg-[var(--dp-tint)] p-6">
          <h2 class="text-lg font-semibold text-[var(--dp-ink)]">Transfer ke rekening dapur</h2>
          <div class="mt-3 flex flex-wrap items-center justify-between gap-3">
            <div class="text-sm">
              <p class="text-[var(--dp-muted)]">{order.bank.name}</p>
              <strong class="block text-lg tracking-wide text-[var(--dp-ink)]">{order.bank.number}</strong>
              <p class="text-xs text-[var(--dp-muted)]">a.n. {order.bank.holder}</p>
            </div>
            <button type="button" class="dp-btn dp-btn-soft px-3.5 text-xs" onclick={() => copyAccount(order!.bank.number)}>
              {#if copied}<Check class="size-3.5" aria-hidden="true" />Tersalin{:else}<Copy class="size-3.5" aria-hidden="true" />Salin{/if}
            </button>
          </div>
          <p class="mt-3 text-xs text-[var(--dp-muted)]">Kirim bukti transfer lewat WhatsApp setelah pembayaran.</p>
        </section>
      {/if}

      {#if company?.whatsapp}
        <a class="dp-btn dp-btn-primary w-full" target="_blank" rel="noopener" href={waLink(company.whatsapp, `Halo ${company.business_name}, saya mau tanya pesanan ${order.number}.`)}>
          <MessageCircle class="size-4" aria-hidden="true" />
          Hubungi dapur lewat WhatsApp
        </a>
      {/if}
    {/if}
  </main>
</div>
