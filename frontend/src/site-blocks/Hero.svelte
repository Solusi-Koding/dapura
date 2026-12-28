<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { formatIDR } from '../lib/format';
  import { dayMonth, dayName } from '../lib/kitchen';
  import Photo from '../components/Photo.svelte';
  import Pic from '../site/Pic.svelte';
  import { site } from '../site/state.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import { days, shop } from './shop.svelte';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const cover = $derived(block.variant === 'foto');
  const centered = $derived(block.variant === 'tengah');
  onMount(() => shop.start());
</script>

{#if cover}
  <div class="site-backdrop">
    <Pic bare src={p.image} path="image" class="size-full" eager />
    <div class="pointer-events-none absolute inset-0 bg-[color-mix(in_srgb,var(--t-bg)_84%,transparent)]"></div>
  </div>
{/if}

<div class={['mx-auto grid max-w-6xl items-center gap-8 px-5', centered && 'justify-items-center', !cover && !centered && 'lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)] lg:gap-12']}>
  <div class={['relative', centered && 'grid justify-items-center text-center', (cover || centered) && 'max-w-3xl']}>
    {#if p.eyebrow || site.edit}
      <p class="mb-4 text-xs font-semibold tracking-wide text-[var(--dp-second)] uppercase">
        <Txt tag="span" value={p.eyebrow} path="eyebrow" />{site.company?.city && p.eyebrow ? ` · ${site.company.city}` : ''}
      </p>
    {/if}
    <Txt tag="h1" class="dp-h1" value={p.title} path="title" />
    <p class="mt-5 max-w-lg text-base leading-relaxed text-[var(--dp-muted)] sm:text-lg">
      {#if p.tagline && site.company?.tagline}{site.company.tagline.replace(/\.?$/, '.')}{' '}{/if}<Txt tag="span" value={p.text} path="text" />
    </p>

    <div class={['mt-7', centered && 'grid justify-items-center']}>
      <Txt tag="span" class="mb-2 block text-xs font-semibold tracking-wide text-[var(--dp-muted)] uppercase" value={p.when} path="when" />
      <div class="flex flex-wrap gap-2">
        {#each p.dates ? days.slice(1, 3) : [] as d (d)}
          <button type="button" onclick={() => shop.showMenu(d)} class={`dp-btn text-sm ${shop.date === d ? 'dp-btn-second' : 'dp-btn-soft'}`}>{dayName(d)}, {dayMonth(d)}</button>
        {/each}
        <button type="button" onclick={() => shop.showMenu()} class="dp-btn dp-btn-primary text-sm"><Txt tag="span" value={p.button} path="button" /></button>
      </div>
    </div>

    {#if p.price || p.points?.length}
      <div class={['mt-8 flex flex-wrap gap-6 border-t border-[var(--dp-line)] pt-5 text-sm', centered && 'justify-center']}>
        {#if p.price}
          <div>
            <strong class="dp-serif block text-xl">{#if shop.lowest !== null}{formatIDR(shop.lowest)}+{:else}Sesuai menu{/if}</strong>
            <span class="text-xs text-[var(--dp-muted)]">Mulai per porsi</span>
          </div>
        {/if}
        {#each p.points ?? [] as point, i (i)}
          <div>
            <Txt tag="strong" class="dp-serif block text-xl" value={point.value} path={`points.${i}.value`} />
            <Txt tag="span" class="text-xs text-[var(--dp-muted)]" value={point.label} path={`points.${i}.label`} />
          </div>
        {/each}
      </div>
    {/if}
  </div>

  {#if !cover}
    <div class={['relative w-full', block.variant === 'kiri' && 'lg:order-first']}>
      <Pic src={p.image} path="image" class={['border border-[var(--dp-line)] shadow-[0_28px_60px_-28px_rgba(43,28,18,0.28)]', centered ? 'aspect-[4/3] sm:aspect-[21/9]' : 'aspect-[4/3.5]']} eager />
      {#if p.featured && shop.featured}
        <div class="dp-paper absolute right-4 bottom-4 left-4 flex items-center gap-3 rounded-2xl border border-[var(--dp-line)] p-3 shadow-lg sm:right-auto sm:bottom-5 sm:left-5 sm:max-w-[18.5rem]">
          <Photo src={shop.featured.photo} alt={shop.featured.name} class="size-13 shrink-0 rounded-xl" eager />
          <div class="min-w-0 flex-1">
            <span class="block text-xs font-semibold tracking-wide text-[var(--dp-second)] uppercase">Siap {dayName(shop.date)}</span>
            <strong class="block truncate text-sm font-bold">{shop.featured.name}</strong>
            <span class="text-xs text-[var(--dp-muted)]">{formatIDR(shop.featured.price)} · {shop.featured.left != null ? `Sisa ${shop.featured.left}` : 'Tersedia'}</span>
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>
