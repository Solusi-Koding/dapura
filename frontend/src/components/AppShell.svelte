<script lang="ts">
  import type { Snippet } from 'svelte';
  import { CalendarDays, ClipboardList, ExternalLink, LogOut, Menu, Plus, ShoppingCart, UtensilsCrossed } from '@lucide/svelte';
  import { menuGroups } from '../lib/menu';
  import { link, navigate, router } from '../lib/router.svelte';
  import { canPickBranch, logout, session } from '../lib/session.svelte';
  import { notifyError } from '../lib/toast.svelte';
  import BranchSwitcher from './BranchSwitcher.svelte';

  let { children }: { children: Snippet } = $props();

  const groups = $derived(menuGroups());

  const phone = [
    { href: '/admin', label: 'Jadwal', icon: CalendarDays },
    { href: '/admin/orders', label: 'Pesanan', icon: ClipboardList },
    { href: '/admin/shopping', label: 'Belanja', icon: ShoppingCart },
    { href: '/admin/more', label: 'Lainnya', icon: Menu },
  ];

  const tabs = [['hari', 'Hari ini'], ['besok', 'Besok'], ['minggu', 'Minggu ini']];
  const tab = $derived(new URLSearchParams(router.search).get('lihat') ?? 'hari');
  const active = (href: string) => (href === '/admin' ? router.path === href : router.path === href || router.path.startsWith(`${href}/`));
  const inMore = $derived(['/admin/more', '/admin/menu', '/admin/stock', '/admin/cash', '/admin/books', '/admin/settings'].includes(router.path));
  const hideBranchSwitcher = $derived(
    router.path === '/admin/settings' ||
    router.path === '/admin/more' ||
    /^\/admin\/orders\/\d+\/edit$/.test(router.path),
  );

  async function leave() {
    try {
      await logout();
      navigate('/admin/login', true);
    } catch (err) {
      notifyError(err);
    }
  }
</script>

<div class="min-h-dvh lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
<aside class="on-leaf sticky top-0 hidden h-dvh flex-col gap-3 bg-leaf p-3 text-on-leaf lg:flex">
  <a href="/admin" onclick={(e) => link(e, '/admin')} class="flex min-h-11 items-center gap-2.5 px-1">
    <span class="grid size-9 shrink-0 place-items-center rounded-full bg-white/15 text-white"><UtensilsCrossed class="size-4" aria-hidden="true" /></span>
    <strong class="min-w-0 truncate font-display text-lg leading-tight font-semibold text-white">{session.company?.business_name ?? 'Dapura'}</strong>
  </a>
  <a class="btn btn-primary" href="/admin/orders/new" onclick={(e) => link(e, '/admin/orders/new')}><Plus class="size-4" aria-hidden="true" />Pesanan baru</a>
  <nav class="-mx-1 grid min-h-0 flex-1 content-start gap-4 overflow-y-auto p-1" aria-label="Menu utama">
    {#each groups as group (group.title)}
      <div class="grid gap-0.5" role="group" aria-label={group.title}>
        <p class="px-3 pb-1 text-xs font-semibold text-on-leaf-muted" aria-hidden="true">{group.title}</p>
        {#each group.items as item (item.href)}
          {const Icon = $derived(item.icon)}
          {const on = $derived(active(item.href))}
          <a href={item.href} onclick={(e) => link(e, item.href)} aria-current={on ? 'page' : undefined}
            class={['flex min-h-10 items-center gap-3 rounded-control px-3 text-sm font-semibold', on ? 'bg-surface text-leaf' : 'text-on-leaf hover:bg-white/10']}>
            <Icon class="size-4 shrink-0" aria-hidden="true" />{item.label}
          </a>
        {/each}
      </div>
    {/each}
  </nav>
  <div class="border-t border-white/25 pt-2">
    <a href="/" class="flex min-h-11 items-center gap-3 px-3 text-sm text-on-leaf-muted hover:text-white"><ExternalLink class="size-4 shrink-0" aria-hidden="true" />Halaman pelanggan</a>
    <button type="button" class="flex min-h-11 w-full items-center gap-3 px-3 text-left text-sm text-on-leaf-muted hover:text-white" onclick={leave}><LogOut class="size-4 shrink-0" aria-hidden="true" /><span class="min-w-0 truncate">Keluar ({session.user?.name})</span></button>
  </div>
</aside>

<div class="min-w-0">
<header class="sticky top-0 z-30 lg:hidden shadow-[0_1px_0_var(--color-line)]">
  <div class="on-leaf bg-leaf text-on-leaf">
    <div class="mx-auto flex max-w-6xl items-center gap-3 px-4 py-2.5">
      <a href="/admin" onclick={(e) => link(e, '/admin')} class="mr-auto flex min-h-11 min-w-0 items-center gap-2.5">
        <span class="grid size-9 shrink-0 place-items-center rounded-full bg-white/15 text-white">
          <UtensilsCrossed class="size-4" aria-hidden="true" />
        </span>
        <span class="min-w-0">
          <strong class="block truncate font-display text-lg leading-tight font-semibold text-white">{session.company?.business_name ?? 'Dapura'}</strong>
          <span class="hidden text-xs text-on-leaf-muted sm:block">Meja kerja dapur</span>
        </span>
      </a>

      {#if !hideBranchSwitcher}
        <div class="hidden text-ink sm:block [&_.input]:bg-white [&_.input]:border-transparent [&_.input]:text-sm"><BranchSwitcher /></div>
      {/if}

      <a class="btn btn-primary px-3.5 sm:px-4" href="/admin/orders/new" onclick={(e) => link(e, '/admin/orders/new')}>
        <Plus class="size-4" aria-hidden="true" />
        <span class="hidden sm:inline">Pesanan baru</span>
        <span class="sm:hidden">Baru</span>
      </a>

      <button type="button" aria-label="Keluar" title="Keluar" class="hidden min-h-11 items-center gap-1.5 rounded-control px-3 text-sm font-medium text-on-leaf-muted hover:bg-white/10 hover:text-white md:inline-flex" onclick={leave}>
        <LogOut class="size-4" aria-hidden="true" />
        <span>Keluar</span>
      </button>
    </div>

    {#if router.path === '/admin'}
      <nav class="grid grid-cols-3 gap-1 px-3 pb-2.5 md:hidden" aria-label="Pilih hari">
        {#each tabs as [id, label] (id)}
          <a href={`/admin?lihat=${id}`} onclick={(e) => link(e, `/admin?lihat=${id}`)} aria-current={tab === id ? 'page' : undefined}
            class={`flex min-h-11 items-center justify-center rounded-full text-sm font-semibold ${tab === id ? 'bg-[#f7d47c] text-ink' : 'text-on-leaf-muted hover:text-white'}`}>{label}</a>
        {/each}
      </nav>
    {/if}
  </div>
</header>

<main class="mx-auto max-w-6xl px-4 py-5 pb-28 md:pt-7 lg:px-6 lg:pb-12">
  {#if session.user && !hideBranchSwitcher}<div class="mb-4 sm:hidden"><BranchSwitcher /></div>{/if}
  {#if canPickBranch() && !hideBranchSwitcher}<div class="mb-4 hidden justify-end lg:flex"><BranchSwitcher /></div>{/if}
  {@render children()}
</main>
</div>
</div>

<!-- Mobile Bottom Navigation -->
<nav class="fixed inset-x-0 bottom-0 z-30 grid grid-cols-4 border-t border-line bg-surface lg:hidden" aria-label="Menu bawah">
  {#each phone as item (item.href)}
    {const Icon = $derived(item.icon)}
    {const on = $derived(item.href === '/admin/more' ? inMore : active(item.href))}
    <a
      href={item.href}
      onclick={(e) => link(e, item.href)}
      aria-current={on ? 'page' : undefined}
      class={`grid min-h-15 place-items-center content-center gap-0.5 border-t-[3px] text-xs ${
        on ? 'border-leaf font-semibold text-leaf' : 'border-transparent text-muted'
      }`}
    >
      <Icon class="size-5" aria-hidden="true" />
      <span>{item.label}</span>
    </a>
  {/each}
</nav>
