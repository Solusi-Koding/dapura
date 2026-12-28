<script lang="ts">
  import '../pages/public/public.css';
  import { CheckCircle2, MapPin } from '@lucide/svelte';
  import Cta from '../site/Cta.svelte';
  import Pic from '../site/Pic.svelte';
  import { site } from '../site/state.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const places = $derived(site.branches.length ? site.branches : site.company?.address ? [{ id: 0, name: site.company.business_name, address: site.company.address, city: site.company.city }] : []);
</script>

<div class="mx-auto grid max-w-6xl items-center gap-10 px-5 lg:grid-cols-[minmax(0,1.08fr)_minmax(0,0.92fr)]">
  <Pic src={p.image} path="image" class={['aspect-[16/10] shadow-2xl', block.variant === 'kanan' && 'lg:order-last']} />
  <div>
    <p class="inline-flex items-center gap-1.5 text-xs font-semibold tracking-wide text-[var(--dp-accent)] uppercase">
      <MapPin class="size-3.5" aria-hidden="true" />
      <Txt tag="span" value={p.eyebrow} path="eyebrow" />
    </p>
    <Txt tag="h2" class="dp-h2 mt-2" value={p.title} path="title" />
    <Txt class="mt-3 text-sm leading-relaxed text-[var(--dp-muted)]" value={p.text || site.company?.description || ''} path="text" />
    <ul class="mt-6 space-y-3">
      {#each places as b (b.id)}
        <li class="flex items-start gap-3 rounded-2xl border border-[var(--dp-line)] bg-[var(--dp-surface)] p-4">
          <CheckCircle2 class="mt-0.5 size-5 shrink-0 text-[var(--dp-accent)]" aria-hidden="true" />
          <div>
            <strong class="block text-base font-semibold">{b.name}</strong>
            <span class="text-sm text-[var(--dp-muted)]">{[b.address, b.city].filter(Boolean).join(', ')}</span>
          </div>
        </li>
      {/each}
    </ul>
    <Cta link={p.cta} path="cta" class="mt-6" />
  </div>
</div>
