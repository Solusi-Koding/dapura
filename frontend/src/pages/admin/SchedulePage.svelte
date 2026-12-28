<script lang="ts">
  import { ChevronLeft, ChevronRight, Printer } from '@lucide/svelte';
  import { api, query } from '../../lib/api';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { addDays, dayName, longDay, nextStep, statusLabel, type Order } from '../../lib/kitchen';
  import { link, navigate, router } from '../../lib/router.svelte';
  import { activeBranches, canPickBranch, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import State from '../../components/State.svelte';

  interface Day { today: string; date: string; week: { date: string; orders: number; portions: number }[]; orders: Order[]; unpaid: Order[]; new: Order[]; low_stock: number; totals: { date: string; name: string; qty: number }[] }

  const view = $derived(new URLSearchParams(router.search).get('lihat') ?? 'hari');
  let date = $state(today());
  let start = $state(today());
  let busy = $state(false);

  let picked = '';
  $effect(() => {
    date = picked || (view === 'besok' ? addDays(today(), 1) : today());
    picked = '';
    start = today();
  });

  const day = resource<Day>(() => `/api/admin/day${query({ date, start, branch_id: session.branchId })}`);
  const data = $derived(day.data);
  const strip = $derived(Array.from({ length: 7 }, (_, i) => addDays(start, i)));
  const summary = (d: string) => data?.week.find((w) => w.date === d);
  const cooking = $derived.by(() => {
    const map = new Map<string, { name: string; qty: number; waiting: number; rows: { order: Order; qty: number; note: string }[] }>();
    for (const order of data?.orders ?? []) {
      if (order.status === 'baru') continue;
      for (const item of order.items) {
        const entry = map.get(item.name) ?? { name: item.name, qty: 0, waiting: 0, rows: [] };
        entry.qty += item.qty;
        if (order.status === 'dikonfirmasi') entry.waiting += item.qty;
        entry.rows.push({ order, qty: item.qty, note: item.note });
        map.set(item.name, entry);
      }
    }
    return [...map.values()];
  });
  const toCook = $derived((data?.orders ?? []).filter((o) => o.status === 'dikonfirmasi').length);
  const going = $derived((data?.orders ?? []).filter((o) => o.status !== 'baru'));
  const totalPortions = $derived(cooking.reduce((sum, c) => sum + c.qty, 0));
  const needsBranch = $derived(canPickBranch() && session.branchId === 0);
  const branchFor = $derived(session.branchId || session.user?.branch_id || activeBranches().find((b) => b.is_main)?.id || 0);

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      notify(done);
      day.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
  const advance = (o: Order) => run(() => api.post(`/api/admin/orders/${o.id}/status`, { to: nextStep[o.status]!.to }), `${o.customer_name}: ${statusLabel[nextStep[o.status]!.to]}.`);
</script>

{#snippet openLink(o: Order, label: string)}
  <a class="inline-flex min-h-11 items-center font-semibold text-ink underline decoration-[#d0c3ae] underline-offset-4 hover:text-leaf hover:decoration-leaf" href={`/admin/orders/${o.id}`} onclick={(e) => link(e, `/admin/orders/${o.id}`)}>{label}</a>
{/snippet}

<div class="grid grid-cols-1 gap-6">
  <!-- 7-day calendar strip -->
  <div class={`${view === 'minggu' ? '' : 'hidden md:block'}`}>
    <div class="flex items-center gap-2">
      <button type="button" class="btn size-11 shrink-0 p-0" aria-label="Minggu sebelumnya" onclick={() => (start = addDays(start, -7))}>
        <ChevronLeft class="size-4" aria-hidden="true" />
      </button>
      <div class="strip flex-1 md:grid md:grid-cols-7">
        {#each strip as d (d)}
          {const s = $derived(summary(d))}
          <button
            type="button"
            aria-pressed={d === date}
            onclick={() => (date = d)}
            class={`grid min-h-20 min-w-24 shrink-0 content-center gap-0.5 rounded-card border p-2.5 text-center transition-colors ${
              d === date
                ? 'border-accent bg-accent text-white'
                : 'border-line bg-surface hover:border-leaf'
            }`}
          >
            <span class={`text-xs font-medium ${d === date ? 'text-white' : 'text-muted'}`}>{dayName(d)}</span>
            <span class="font-display text-lg font-semibold leading-tight">{formatDate(d, { day: 'numeric', month: 'short' })}</span>
            <span class={`text-xs ${d === date ? 'text-white' : s ? 'font-semibold text-leaf' : 'text-muted'}`}>{s ? `${s.orders} pesanan` : 'kosong'}</span>
          </button>
        {/each}
      </div>
      <button type="button" class="btn size-11 shrink-0 p-0" aria-label="Minggu berikutnya" onclick={() => (start = addDays(start, 7))}>
        <ChevronRight class="size-4" aria-hidden="true" />
      </button>
    </div>
  </div>

  <State loading={!data && day.loading} error={day.error} onRetry={day.reload} />

  {#if data && view === 'minggu'}
    <ul class="grid grid-cols-1 gap-3 md:hidden">
      {#each strip as d (d)}
        {const rows = $derived(data.totals.filter((t) => t.date === d))}
        <li class="card p-4">
          <button type="button" class="flex min-h-11 w-full items-center justify-between gap-3 text-left" onclick={() => { picked = d; navigate('/admin'); }}>
            <span class="font-display text-lg font-semibold">{longDay(d)}</span>
            <span class="text-sm font-semibold text-leaf underline underline-offset-4">Buka</span>
          </button>
          <ul class="mt-1 space-y-1 text-sm">
            {#each rows as t (t.name)}<li class="flex justify-between gap-3"><span>{t.name}</span><strong>{t.qty}</strong></li>{:else}<li class="text-muted">Belum ada masakan.</li>{/each}
          </ul>
        </li>
      {/each}
    </ul>
  {/if}

  {#if data}
    <div class={`grid grid-cols-1 gap-6 ${view === 'minggu' ? 'hidden md:grid' : ''}`}>
      <header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-5" aria-busy={day.loading}>
        <div>
          <p class="text-xs font-semibold tracking-wide text-leaf uppercase">Jadwal produksi dapur</p>
          <h1 class="mt-1 text-3xl font-semibold md:text-4xl">{longDay(data.date)}</h1>
          <p class="mt-1 text-sm text-muted">{going.length} pesanan aktif · {totalPortions} porsi dimasak</p>
        </div>
        <div class="grid justify-items-start gap-1.5 sm:justify-items-end">
          <div class="flex flex-wrap gap-2">
            {#if needsBranch}
              <button type="button" class="btn" disabled>
                <Printer class="size-4" aria-hidden="true" />
                Cetak lembar masak
              </button>
            {:else}
              <a class="btn" href={`/api/admin/production.pdf${query({ date: data.date, branch_id: branchFor })}`} target="_blank" rel="noopener">
                <Printer class="size-4" aria-hidden="true" />
                Cetak lembar masak
              </a>
            {/if}
            {#if toCook > 0}
              <button type="button" class="btn btn-leaf" disabled={busy || needsBranch} onclick={() => run(() => api.post('/api/admin/production', { date: data!.date, branch_id: branchFor }), 'Semua pesanan mulai dimasak, stok sudah dipotong.')}>
                Masak semua ({toCook})
              </button>
            {/if}
          </div>
          {#if needsBranch}
            <p class="text-xs font-medium text-warn">Pilih satu cabang dulu untuk mencetak lembar masak atau memasak semua pesanan.</p>
          {/if}
        </div>
      </header>

      {#if data.new.length > 0}
        <section class="rounded-card border border-[#e3b241] bg-[#fbf6e7] p-5" aria-labelledby="baru">
          <h2 id="baru" class="text-xl font-semibold text-ink">Pesanan baru menunggu konfirmasi ({data.new.length})</h2>
          <ul class="mt-3 divide-y divide-[#e3d2a4]">
            {#each data.new as o (o.id)}
              <li class="flex flex-wrap items-center justify-between gap-3 py-3">
                <div class="min-w-0">
                  {@render openLink(o, o.customer_name)}
                  <p class="text-sm text-muted">{longDay(o.due_date)} {o.due_time} · {o.items.map((i) => `${i.qty} ${i.name}`).join(', ')}</p>
                </div>
                <button type="button" class="btn btn-primary" disabled={busy} onclick={() => advance(o)}>Konfirmasi</button>
              </li>
            {/each}
          </ul>
        </section>
      {/if}

      <div class="grid items-start gap-6 md:grid-cols-2">
        <section aria-labelledby="masak" class="min-w-0">
          <h2 id="masak" class="mb-3 text-2xl font-semibold">Yang dimasak</h2>
          {#if cooking.length === 0}
            <p class="card p-5 text-sm text-muted">Tidak ada masakan untuk hari ini.</p>
          {/if}
          <ul class="grid gap-3">
            {#each cooking as c (c.name)}
              <li class="card p-5">
                <div class="flex items-baseline justify-between gap-3">
                  <h3 class="text-xl leading-snug font-semibold">{c.name}</h3>
                  <p class="shrink-0 font-display text-3xl font-semibold text-leaf">{c.qty}</p>
                </div>
                <div class="mt-1.5">
                  {#if c.waiting > 0}
                    <span class="tag tag-warn">{c.waiting} belum dimasak</span>
                  {:else}
                    <span class="tag">Sudah dimasak</span>
                  {/if}
                </div>
                <ul class="mt-3 divide-y divide-line border-t border-line pt-2 text-sm">
                  {#each c.rows as row, i (i)}
                    <li class="flex justify-between gap-3 py-1.5">
                      <span class="min-w-0">{row.order.customer_name}{#if row.note}<em class="block text-xs font-semibold not-italic text-warn">{row.note}</em>{/if}</span>
                      <span class="font-semibold">{row.qty}</span>
                    </li>
                  {/each}
                </ul>
              </li>
            {/each}
          </ul>
        </section>

        <section aria-labelledby="keluar" class="min-w-0">
          <h2 id="keluar" class="mb-3 text-2xl font-semibold">Keluar menurut jam</h2>
          {#if going.length === 0}
            <p class="card p-5 text-sm text-muted">Belum ada pesanan yang harus keluar.</p>
          {/if}
          <ol class="grid gap-3">
            {#each going as o (o.id)}
              <li class="card grid grid-cols-[4.5rem_minmax(0,1fr)] gap-4 p-5">
                <p class="font-display text-xl font-semibold text-ink">{o.due_time}</p>
                <div class="grid gap-1.5">
                  <p>{@render openLink(o, o.customer_name)}</p>
                  <p class="text-sm">{o.items.map((i) => `${i.qty} ${i.name}`).join(', ')}</p>
                  <p class="text-xs text-muted">{o.method === 'delivery' ? `Antar: ${o.address}` : 'Diambil sendiri'}</p>
                  <p class="mt-1 flex flex-wrap gap-1.5">
                    <span class="tag">{statusLabel[o.status]}</span>
                    {#if o.total > o.paid}
                      <span class="tag tag-warn">Kurang {formatIDR(o.total - o.paid)}</span>
                    {:else}
                      <span class="tag">Lunas</span>
                    {/if}
                  </p>
                  {#if nextStep[o.status]}
                    <button type="button" class="btn mt-2 justify-self-start" disabled={busy} onclick={() => advance(o)}>
                      {nextStep[o.status]!.label}
                    </button>
                  {/if}
                </div>
              </li>
            {/each}
          </ol>
        </section>
      </div>

      <div class="grid items-start gap-4 md:grid-cols-[minmax(0,1fr)_19rem]">
        <section aria-labelledby="tagih" class="card overflow-hidden">
          <div class="border-b border-line px-5 py-4">
            <h2 id="tagih" class="text-xl font-semibold">Belum bayar lunas</h2>
          </div>
          {#if data.unpaid.length === 0}
            <p class="p-5 text-sm text-muted">Semua tagihan sampai besok sudah lunas.</p>
          {:else}
            <ul class="divide-y divide-line">
              {#each data.unpaid as o (o.id)}
                <li class="flex items-center justify-between gap-3 px-5 py-3.5">
                  <div class="min-w-0">
                    {@render openLink(o, o.customer_name)}
                    <p class="text-xs text-muted">{o.status === 'selesai' ? `Jatuh tempo ${formatDate(o.pay_due_date)}` : `Keluar ${formatDate(o.due_date)}`}</p>
                  </div>
                  <p class="money text-sm font-semibold text-bad">{formatIDR(o.total - o.paid)}</p>
                </li>
              {/each}
            </ul>
          {/if}
        </section>

        {#if data.low_stock > 0}
          <a class="flex min-h-11 flex-col justify-between rounded-card bg-leaf p-5 text-white hover:bg-leaf-deep" href="/admin/stock" onclick={(e) => link(e, '/admin/stock')}>
            <span class="text-xs font-semibold tracking-wide text-[#f7d47c] uppercase">Perhatian stok</span>
            <strong class="mt-2 font-display text-2xl font-semibold">{data.low_stock} bahan hampir habis</strong>
            <span class="mt-3 text-sm font-semibold underline underline-offset-4">Lihat stok bahan</span>
          </a>
        {/if}
      </div>
    </div>
  {/if}
</div>
