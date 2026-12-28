<script lang="ts">
  let { loading, error = '', empty = '', onRetry }: { loading: boolean; error?: string; empty?: string; onRetry?: () => void } = $props();
</script>

{#if error}
  <div class="card grid justify-items-start gap-3 p-5 text-ink" role="alert">
    <p>{error}</p>
    {#if onRetry}<button class="btn" onclick={onRetry}>Coba lagi</button>{/if}
  </div>
{:else if loading}
  <div class="grid gap-3" aria-label="Memuat" role="status">
    {#each [1, 2, 3] as i (i)}<div class="h-20 animate-pulse rounded-card bg-leaf-soft"></div>{/each}
  </div>
{:else if empty}
  <p class="card p-5 text-muted">{empty}</p>
{/if}
