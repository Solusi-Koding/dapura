<script lang="ts">
  let { qty, min = 1, max, label, disabled = false, onChange }: { qty: number; min?: number; max?: number | null; label: string; disabled?: boolean; onChange: (qty: number) => void } = $props();
  const up = () => onChange(Math.min(qty === 0 ? min : qty + 1, max ?? 5000));
  const down = () => onChange(qty <= min ? 0 : qty - 1);
</script>

{#if qty === 0}
  <button type="button" class="btn w-full" {disabled} onclick={up} aria-label={`Tambah ${label}`}>Tambah{min > 1 ? ` (min. ${min})` : ''}</button>
{:else}
  <div class="flex items-center rounded-control border border-leaf bg-surface">
    <button type="button" class="size-11 shrink-0 text-xl font-semibold" aria-label={`Kurangi ${label}`} onclick={down}>−</button>
    <input class="min-h-11 w-full min-w-0 bg-transparent text-center text-base font-semibold" inputmode="numeric" aria-label={`Jumlah ${label}`} value={qty}
      onchange={(e) => { const n = Number(e.currentTarget.value.replace(/\D/g, '')); onChange(n ? Math.min(Math.max(n, min), max ?? 5000) : 0); e.currentTarget.value = String(qty); }} />
    <button type="button" class="size-11 shrink-0 text-xl font-semibold" aria-label={`Tambah ${label}`} onclick={up} disabled={max != null && qty >= max}>+</button>
  </div>
{/if}
