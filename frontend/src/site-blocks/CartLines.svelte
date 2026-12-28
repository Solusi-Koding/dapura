<script lang="ts">
  import { Minus, Plus } from '@lucide/svelte';
  import { formatIDR } from '../lib/format';
  import { shop } from './shop.svelte';

  let { editable = false }: { editable?: boolean } = $props();
</script>

<ul class="grid gap-3">
  {#each shop.chosen as i (i.id)}
    {const isBlocked = $derived(shop.blockedItem(i))}
    <li class="flex items-start justify-between gap-3 border-b border-[var(--dp-line)] pb-3 text-sm last:border-b-0 last:pb-0">
      <div class="min-w-0 flex-1">
        <strong class="block font-semibold">{i.name}</strong>
        <span class="text-xs text-[var(--dp-muted)]">{formatIDR(i.price)} / porsi</span>
        {#if !i.available}
          <span class="mt-0.5 block text-xs font-semibold text-[var(--dp-accent)]">{i.reason}</span>
        {:else if isBlocked}
          <span class="mt-0.5 block text-xs font-semibold text-[var(--dp-accent)]">Tinggal {i.left} porsi</span>
        {/if}
        <div class="mt-2 flex flex-wrap items-center gap-2">
          {#if editable && i.available}
            <div class="inline-flex items-center gap-1 rounded-full border border-[var(--dp-line-strong)] bg-[var(--dp-tint)] p-0.5">
              <button type="button" class="grid size-11 place-items-center rounded-full hover:bg-[var(--dp-surface)]" aria-label={`Kurangi ${i.name}`} onclick={() => shop.setQty(i, shop.cart[i.id] <= i.min_order ? 0 : shop.cart[i.id] - 1)}>
                <Minus class="size-4" aria-hidden="true" />
              </button>
              <span class="min-w-7 text-center text-sm font-bold">{shop.cart[i.id]}</span>
              <button type="button" class="grid size-11 place-items-center rounded-full hover:bg-[var(--dp-surface)]" aria-label={`Tambah ${i.name}`} disabled={i.left != null && shop.cart[i.id] >= i.left} onclick={() => shop.setQty(i, shop.cart[i.id] + 1)}>
                <Plus class="size-4" aria-hidden="true" />
              </button>
            </div>
          {/if}
          {#if isBlocked}
            <button
              type="button"
              class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-full border border-[var(--dp-accent)] bg-[var(--dp-surface)] px-3 text-xs font-semibold text-[var(--dp-accent)] hover:bg-[var(--dp-accent-soft)]"
              aria-label={`Hapus ${i.name} dari keranjang`}
              onclick={() => shop.setQty(i, 0)}
            >
              Hapus
            </button>
          {/if}
        </div>
      </div>
      <span class={`shrink-0 font-semibold ${isBlocked ? 'text-[var(--dp-muted)] line-through' : ''}`}>{formatIDR(i.price * shop.cart[i.id])}</span>
    </li>
  {/each}
</ul>
<div class="mt-4 flex items-baseline justify-between gap-2 border-t border-[var(--dp-line-strong)] pt-3">
  <span class="text-sm font-medium text-[var(--dp-muted)]">
    {#if shop.blocked > 0}
      Total siap ({shop.portions} porsi)
      <span class="block text-xs font-semibold text-[var(--dp-accent)]">{shop.blocked} menu belum siap</span>
    {:else}
      Total menu ({shop.portions})
    {/if}
  </span>
  <strong class="dp-serif text-2xl">{formatIDR(shop.total)}</strong>
</div>
