<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { CalendarDays, ShoppingBag } from '@lucide/svelte';
  import { formatIDR, today } from '../lib/format';
  import { addDays, dayMonth, dayName, longDay } from '../lib/kitchen';
  import Photo from '../components/Photo.svelte';
  import State from '../components/State.svelte';
  import Stepper from '../components/Stepper.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import CartLines from './CartLines.svelte';
  import { days, kitchens, shop, type Item } from './shop.svelte';

  let { block }: { block: Block } = $props();
  const list = $derived(block.variant === 'daftar');
  onMount(() => shop.start());

  const low = (item: Item) => item.available && item.left != null && item.left <= Math.max(item.min_order * 3, 6);
</script>

{#snippet stock(item: Item, cls: string)}
  <span class={`rounded-full px-3 py-1 text-xs font-semibold ${!item.available ? 'bg-[var(--dp-ink)] text-[var(--dp-bg)]' : low(item) ? 'bg-[var(--dp-kunyit)] text-[#2b1c12]' : 'bg-[var(--dp-second-soft)] text-[var(--dp-second)]'} ${cls}`}>
    {#if !item.available}{item.reason}{:else if item.left != null}Sisa {item.left} porsi{:else}Tersedia{/if}
  </span>
{/snippet}

{#snippet order(item: Item)}
  {#if item.available}
    <div class="dp-stepper-wrap"><Stepper qty={shop.cart[item.id] ?? 0} min={item.min_order} max={item.left} label={item.name} onChange={(q) => shop.setQty(item, q)} /></div>
  {:else if item.reason_code === 'lead_time' && item.lead_days && item.lead_days > 0}
    <button type="button" class="dp-btn dp-btn-soft w-full text-sm" onclick={() => shop.toFirstDate(item)}>
      <CalendarDays class="size-4 text-[var(--dp-accent)]" aria-hidden="true" />
      Lihat tanggal {dayMonth(addDays(today(), item.lead_days))}
    </button>
  {:else}
    <button type="button" class="dp-btn dp-btn-soft w-full text-sm" disabled>{item.reason_code === 'full' ? 'Sudah penuh' : 'Belum tersedia'}</button>
  {/if}
{/snippet}

<div class="mx-auto max-w-6xl scroll-mt-24 px-5" data-menu>
  <div class="flex flex-wrap items-end justify-between gap-4">
    <div>
      <p class="flex items-center gap-1.5 text-xs font-semibold tracking-wider text-[var(--dp-second)] uppercase">
        <CalendarDays class="size-3.5" aria-hidden="true" />
        <Txt tag="span" value={block.props.eyebrow} path="eyebrow" />
      </p>
      <h2 class="dp-h2 mt-1">{longDay(shop.date)}</h2>
      <Txt class="mt-2 max-w-xl text-sm text-[var(--dp-muted)]" value={block.props.text} path="text" />
    </div>

    {#if kitchens().length > 1}
      <div class="flex flex-wrap items-center gap-1.5 rounded-full border border-[var(--dp-line-strong)] bg-[var(--dp-surface)] p-1" role="group" aria-label="Pilih dapur">
        {#each kitchens() as b (b.id)}
          <button type="button" aria-pressed={shop.branchId === b.id} onclick={() => shop.setBranch(b.id)} class={`min-h-11 rounded-full px-4 text-xs font-semibold transition-colors ${shop.branchId === b.id ? 'bg-[var(--dp-second)] text-[var(--dp-second-soft)]' : 'text-[var(--dp-muted)] hover:text-[var(--dp-ink)]'}`}>{b.name}</button>
        {/each}
      </div>
    {/if}
  </div>

  <div class="dp-strip mt-5" role="group" aria-label="Pilih tanggal pengiriman">
    {#each days as d (d)}
      {const selected = $derived(d === shop.date)}
      <button
        type="button"
        aria-pressed={selected}
        onclick={() => shop.setDate(d)}
        class={`flex min-h-16 min-w-[4.7rem] shrink-0 flex-col items-center justify-center rounded-[min(var(--s-radius),1rem)] border px-3 py-2 text-center leading-tight transition-all ${selected ? 'border-[var(--dp-primary)] bg-[var(--dp-primary)] text-[var(--dp-on)] shadow-md' : 'border-[var(--dp-line-strong)] bg-[var(--dp-surface)] hover:border-[var(--dp-ink)]'}`}
      >
        <span class={`text-xs font-medium ${selected ? '' : 'text-[var(--dp-muted)]'}`}>{dayName(d)}</span>
        <span class="mt-0.5 text-sm font-bold">{dayMonth(d)}</span>
      </button>
    {/each}
  </div>

  {#if shop.categories.length > 2}
    <div class="mt-4 flex flex-wrap gap-2" role="group" aria-label="Filter kategori">
      {#each shop.categories as cat (cat)}
        <button
          type="button"
          aria-pressed={shop.category === cat}
          onclick={() => (shop.category = cat)}
          class={`min-h-11 rounded-full border px-4 text-xs font-semibold transition-colors ${shop.category === cat ? 'border-[var(--dp-ink)] bg-[var(--dp-ink)] text-[var(--dp-bg)]' : 'border-[var(--dp-line-strong)] bg-[var(--dp-surface)] text-[var(--dp-muted)] hover:border-[var(--dp-ink)] hover:text-[var(--dp-ink)]'}`}
        >
          {cat}
        </button>
      {/each}
    </div>
  {/if}

  <div class="mt-7 lg:grid lg:grid-cols-[minmax(0,1fr)_20.5rem] lg:items-start lg:gap-7">
    <div class="min-w-0">
      <State loading={shop.loading} error={shop.error} empty={!shop.loading && shop.visible.length === 0 ? 'Menu belum tersedia untuk filter ini.' : ''} onRetry={() => shop.load()} />
      {#if !shop.loading && !shop.error && shop.visible.length > 0}
        <ul class={['grid gap-4', !list && 'sm:grid-cols-2']}>
          {#each shop.visible as item, n (item.id)}
            <li class={['dp-menu-card min-w-0 overflow-hidden rounded-[min(var(--s-radius),1.25rem)] border bg-[var(--dp-surface)] transition-colors', list ? 'grid grid-cols-[7.5rem_minmax(0,1fr)] sm:grid-cols-[11rem_minmax(0,1fr)]' : 'flex flex-col', shop.cart[item.id] > 0 ? 'border-[var(--dp-second)] ring-1 ring-[var(--dp-second)]' : 'border-[var(--dp-line)] hover:border-[var(--dp-line-strong)]']}>
              <div class="relative overflow-hidden bg-[var(--dp-tint)]">
                <Photo src={item.photo} alt={item.name} eager={n < 4} class={`dp-card-img w-full ${list ? 'h-full' : 'aspect-[4/3]'} ${item.available ? '' : 'opacity-90'}`} />
                {#if !list}
                  {@render stock(item, 'absolute top-3 left-3')}
                  {#if item.category}<span class="absolute top-3 right-3 rounded-full bg-[var(--dp-surface)] px-2.5 py-0.5 text-xs font-semibold text-[var(--dp-muted)]">{item.category}</span>{/if}
                {/if}
              </div>

              <div class="flex flex-1 flex-col p-4 sm:p-5">
                {#if list}{@render stock(item, 'mb-2 self-start')}{/if}
                <div class={['flex items-start justify-between gap-x-3 gap-y-1', list && 'flex-wrap']}>
                  <h3 class="text-xl leading-snug">{item.name}</h3>
                  <strong class="shrink-0 text-base font-bold text-[var(--dp-accent)]">{formatIDR(item.price)}</strong>
                </div>
                <p class="mt-1.5 text-sm leading-relaxed text-[var(--dp-muted)]">{item.description}</p>
                {#if item.min_order > 1}<p class="mt-2 text-xs font-medium text-[var(--dp-muted)]">Minimal pesan {item.min_order} porsi</p>{/if}
                <div class={['mt-auto pt-4', list && 'sm:max-w-64']}>{@render order(item)}</div>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>

    <aside class="sticky top-22 hidden rounded-[var(--s-radius)] border border-[var(--dp-line-strong)] bg-[var(--dp-surface)] p-6 shadow-[0_18px_46px_-26px_rgba(43,28,18,0.2)] lg:block" aria-label="Keranjang pesanan">
      <div class="flex items-center justify-between gap-2 border-b border-[var(--dp-line)] pb-4">
        <div>
          <h2 class="text-2xl leading-none">Keranjang</h2>
          <p class="mt-1 text-xs font-medium text-[var(--dp-muted)]">{longDay(shop.date)}</p>
        </div>
        <span class="grid size-9 place-items-center rounded-full bg-[var(--dp-second-soft)] text-[var(--dp-second)]"><ShoppingBag class="size-4" aria-hidden="true" /></span>
      </div>

      <div class="mt-4">
        {#if shop.chosen.length === 0}
          <div class="rounded-2xl bg-[var(--dp-tint)] px-4 py-6 text-center text-sm text-[var(--dp-muted)]">
            <p>Belum ada menu dipilih.</p>
            <p class="mt-1 text-xs">Tambahkan menu dari daftar di samping.</p>
          </div>
        {:else}
          <CartLines editable />
          {#if shop.blocked > 0}
            <p class="mt-3 rounded-xl bg-[var(--dp-accent-soft)] px-3 py-2 text-xs font-medium text-[var(--dp-accent)]">
              Ada {shop.blocked} menu yang tidak tersedia untuk tanggal ini. Sesuaikan jumlah atau pindah tanggal.
            </p>
          {/if}
          <button type="button" class="dp-btn dp-btn-primary mt-4 w-full justify-center" disabled={shop.orderable.length === 0 || shop.blocked > 0} onclick={() => (shop.open = true)}>Lanjut isi data pemesan</button>
        {/if}
      </div>
    </aside>
  </div>
</div>
