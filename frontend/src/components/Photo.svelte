<script lang="ts">
  let { src, alt, class: cls = '', eager = false, width = 1024, height = 1024 }: { src: string; alt: string; class?: string; eager?: boolean; width?: number; height?: number } = $props();
  let failed = $state('');
</script>

{#if src && failed !== src}
  <img {src} {alt} {width} {height} loading={eager ? 'eager' : 'lazy'} decoding="async" class={`bg-leaf-soft object-cover ${cls}`} onerror={() => (failed = src)} />
{:else}
  <span role="img" aria-label={alt} class={`grid place-items-center overflow-hidden bg-leaf-soft font-display text-3xl font-bold text-leaf ${cls}`}>{alt.slice(0, 1).toUpperCase()}</span>
{/if}
