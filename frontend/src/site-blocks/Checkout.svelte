<script lang="ts">
  import '../pages/public/public.css';
  import { CalendarDays, Clock, ShoppingBag } from '@lucide/svelte';
  import { api } from '../lib/api';
  import { formatIDR, waLink } from '../lib/format';
  import { dayMonth, dayName, longDay } from '../lib/kitchen';
  import { navigate } from '../lib/router.svelte';
  import Modal from '../components/Modal.svelte';
  import { site } from '../site/state.svelte';
  import CartLines from './CartLines.svelte';
  import { kitchens, shop } from './shop.svelte';

  let busy = $state(false);
  let formError = $state('');
  let form = $state({ name: '', phone: '', method: 'pickup', time: '10:00', address: '', note: '' });

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    formError = '';
    const company = site.company;
    // Opened before the request: browsers block windows opened after an await.
    const chat = company?.whatsapp ? window.open('', '_blank') : null;
    try {
      const res = await api.post<{ token: string; number: string; total: number }>('/api/public/orders', {
        branch_id: shop.branchId, customer_name: form.name, phone: form.phone, method: form.method, due_date: shop.date, due_time: form.time,
        address: form.address, note: form.note, request_key: shop.key, items: shop.orderable.map((i) => ({ menu_id: i.id, qty: shop.cart[i.id] })),
      });
      const text = [
        `Halo ${company?.business_name}, saya ${form.name} sudah mengirim pesanan ${res.number}.`,
        ...shop.orderable.map((i) => `- ${shop.cart[i.id]} x ${i.name}`),
        `${form.method === 'delivery' ? `Diantar ke ${form.address}` : 'Diambil'}, ${longDay(shop.date)} pukul ${form.time}.`,
        `Perkiraan total ${formatIDR(res.total)}. Status: ${location.origin}/pesanan/${res.token}`,
      ].join('\n');
      if (chat && company) chat.location.href = waLink(company.whatsapp, text);
      shop.clear();
      shop.load();
      navigate(`/pesanan/${res.token}`);
    } catch (err) {
      chat?.close();
      formError = err instanceof Error ? err.message : 'Gagal mengirim.';
    } finally {
      busy = false;
    }
  }
</script>

{#if shop.chosen.length > 0}
  <!-- Keeps the end of the footer reachable above the fixed bar. -->
  <div class="h-20 lg:hidden" aria-hidden="true"></div>
  <div class="fixed inset-x-0 bottom-0 z-30 border-t border-[var(--dp-line-strong)] bg-[var(--dp-surface)] p-3 shadow-2xl lg:hidden">
    <button type="button" class="dp-btn dp-btn-primary w-full justify-between text-sm" onclick={() => (shop.open = true)}>
      <span class="flex items-center gap-2"><ShoppingBag class="size-4" aria-hidden="true" />{shop.blocked > 0 ? `${shop.orderable.length} siap, ${shop.blocked} cek` : `${shop.chosen.length} menu`} · {dayName(shop.date)} {dayMonth(shop.date)}</span>
      <strong class="font-bold">{formatIDR(shop.total)}</strong>
    </button>
  </div>
{/if}

{#if shop.open}
  <div class="dp-modal-wrap">
    <Modal title="Data pemesan" onClose={() => (shop.open = false)}>
      <form class="grid grid-cols-1 gap-4" onsubmit={submit}>
        <div class="rounded-2xl bg-[var(--dp-tint)] p-4">
          <p class="mb-2 flex items-center gap-1.5 text-sm font-semibold text-[var(--dp-second)]"><CalendarDays class="size-4" aria-hidden="true" />{longDay(shop.date)}</p>
          <CartLines />
        </div>
        {#if kitchens().length > 1}
          <label class="field">Pilih dapur<select class="input rounded-xl" value={shop.branchId} onchange={(e) => shop.setBranch(Number(e.currentTarget.value))}>{#each kitchens() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>
        {/if}
        <label class="field">Nama lengkap<input class="input rounded-xl" required maxlength="80" autocomplete="name" bind:value={form.name} /></label>
        <label class="field">Nomor WhatsApp<input class="input rounded-xl" required type="tel" maxlength="20" autocomplete="tel" placeholder="08..." bind:value={form.phone} /></label>
        <fieldset class="grid grid-cols-2 gap-2">
          <legend class="mb-1.5 text-sm font-semibold">Cara penerimaan</legend>
          <button type="button" class={`dp-btn min-h-11 text-sm ${form.method === 'pickup' ? 'dp-btn-second' : 'dp-btn-soft'}`} aria-pressed={form.method === 'pickup'} onclick={() => (form.method = 'pickup')}>Ambil sendiri</button>
          <button type="button" class={`dp-btn min-h-11 text-sm ${form.method === 'delivery' ? 'dp-btn-second' : 'dp-btn-soft'}`} aria-pressed={form.method === 'delivery'} onclick={() => (form.method = 'delivery')}>Diantar</button>
        </fieldset>
        {#if form.method === 'delivery'}
          <label class="field">Alamat pengantaran<textarea class="input rounded-xl" required maxlength="300" rows="2" bind:value={form.address}></textarea></label>
        {/if}
        <label class="field">
          <span class="flex items-center gap-1.5"><Clock class="size-3.5 text-[var(--dp-muted)]" aria-hidden="true" />Perkiraan jam</span>
          <input class="input rounded-xl" type="time" required bind:value={form.time} />
        </label>
        <label class="field">Catatan tambahan (opsional)<input class="input rounded-xl" maxlength="500" placeholder="Mis. sambal dipisah, tambah kartu ucapan" bind:value={form.note} /></label>
        {#if formError}<p class="rounded-xl bg-[var(--dp-accent-soft)] px-3 py-2 text-sm font-semibold text-[var(--dp-accent)]" role="alert">{formError}</p>{/if}
        <button class="dp-btn dp-btn-primary w-full" disabled={busy || shop.loading || shop.orderable.length === 0 || shop.blocked > 0}>{busy ? 'Mengirim…' : 'Kirim pesanan & buka WhatsApp'}</button>
        <p class="text-center text-xs text-[var(--dp-muted)]">Belum perlu transfer sekarang. Pesanan berlaku setelah dikonfirmasi dapur.</p>
      </form>
    </Modal>
  </div>
{/if}
