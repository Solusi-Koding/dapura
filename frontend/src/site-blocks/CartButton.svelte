<script lang="ts">
  import '../pages/public/public.css';
  import { ShoppingBag } from '@lucide/svelte';
  import Cta from '../site/Cta.svelte';
  import type { Link } from '../site/types';
  import { shop } from './shop.svelte';

  let { cta }: { cta: Link } = $props();
</script>

{#if shop.chosen.length > 0}
  <button type="button" class="dp-btn dp-btn-primary text-sm" onclick={() => (shop.open = true)}>
    <ShoppingBag class="size-4" aria-hidden="true" />
    {shop.chosen.length} menu
  </button>
{:else}
  <Cta link={cta} class="min-h-11! px-4! py-2! text-[0.92rem]!" />
{/if}
