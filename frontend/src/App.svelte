<script lang="ts">
  import { onMount, untrack, type Component } from 'svelte';
  import { arrive, navigate, router } from './lib/router.svelte';
  import { isManager, isOwner, loadCompany, restore, session } from './lib/session.svelte';
  import Entering from './components/Entering.svelte';
  import Toast from './components/Toast.svelte';
  import State from './components/State.svelte';
  import Site from './site/Site.svelte';
  import { siteTitle } from './site/state.svelte';

  const isAdmin = $derived(router.path === '/admin' || router.path.startsWith('/admin/'));
  const tracked = $derived(router.path.match(/^\/pesanan\/([^/]+)$/)?.[1]);

  // The admin side is split off so visitors only download the storefront.
  type Loader = () => Promise<{ default: Component<any> }>;
  const pages: Record<string, Loader> = {
    '/admin': () => import('./pages/admin/SchedulePage.svelte'),
    '/admin/orders': () => import('./pages/admin/OrdersPage.svelte'),
    '/admin/shopping': () => import('./pages/admin/ShoppingPage.svelte'),
    '/admin/menu': () => import('./pages/admin/MenuPage.svelte'),
    '/admin/stock': () => import('./pages/admin/StockPage.svelte'),
    '/admin/cash': () => import('./pages/admin/CashPage.svelte'),
    '/admin/books': () => import('./pages/admin/BooksPage.svelte'),
    '/admin/settings': () => import('./pages/admin/SettingsPage.svelte'),
    '/admin/more': () => import('./pages/admin/MorePage.svelte'),
  };
  const route = $derived.by(() => {
    const order = router.path.match(/^\/admin\/orders\/(\d+)(\/edit)?$/);
    if (router.path === '/admin/orders/new') return { load: () => import('./pages/admin/OrderFormPage.svelte') as ReturnType<Loader>, props: {} };
    if (order) {
      const load: Loader = order[2] ? () => import('./pages/admin/OrderFormPage.svelte') : () => import('./pages/admin/OrderDetailPage.svelte');
      return { load, props: { id: Number(order[1]) } };
    }
    let path = router.path;
    if ((path === '/admin/books' && !isManager()) || (path === '/admin/settings' && !isOwner())) path = '/admin';
    return { load: pages[path] ?? pages['/admin'], props: {} };
  });

  onMount(() => {
    loadCompany().catch(() => {});
  });

  async function enter() {
    if (router.path !== '/admin/login' && !session.ready) await restore();
    // A failed download is reported by the page itself.
    await Promise.all(session.user ? [import('./components/AppShell.svelte'), router.path === '/admin/site' && isOwner() ? import('./site/editor/SiteEditor.svelte') : route.load()] : [import('./pages/admin/LoginPage.svelte')]).catch(() => {});
    await arrive();
    // Fetched while the password is being typed, so signing in opens the workspace at once.
    if (!session.user) Promise.all([import('./components/AppShell.svelte'), pages['/admin']()]).catch(() => {});
  }

  $effect(() => {
    if (router.entering) untrack(enter);
  });

  $effect(() => {
    if (isAdmin && !router.entering && router.path !== '/admin/login' && !session.ready && !session.user) {
      restore();
    }
  });

  $effect(() => {
    if (!session.ready || !isAdmin) return;
    if (!session.user && router.path !== '/admin/login') navigate('/admin/login', true);
    if (session.user && router.path === '/admin/login') navigate('/admin', true);
  });

  $effect(() => {
    const name = session.company?.business_name;
    if (name) document.title = isAdmin ? `Dapur ${name}` : tracked ? `Status pesanan, ${name}` : siteTitle() || `Pesan ${name}: nasi box, kue, jajan pasar`;
  });
</script>

<Toast />
{#if router.entering && !router.cold}<Entering />{/if}
{#if router.entering && router.cold}
  <Entering full />
{:else if router.path === '/admin/login' && !router.entering}
  {#await import('./pages/admin/LoginPage.svelte')}<Entering full />{:then page}<page.default />{/await}
{:else if isAdmin && !router.entering}
  {#if session.user && session.ready && router.path === '/admin/site' && isOwner()}
    {#await import('./site/editor/SiteEditor.svelte')}<Entering full />{:then page}<page.default />{:catch}<State loading={false} error="Editor gagal dimuat. Muat ulang." />{/await}
  {:else if session.user && session.ready && session.company}
    {#await import('./components/AppShell.svelte')}<Entering full />{:then shell}
      <shell.default>
        {#key router.path}
          {#await route.load()}
            <State loading />
          {:then page}
            <page.default {...route.props} />
          {:catch}
            <State loading={false} error="Halaman gagal dimuat. Muat ulang." />
          {/await}
        {/key}
      </shell.default>
    {/await}
  {:else if !session.ready || (session.user && !session.company)}
    <Entering full />
  {/if}
{:else if tracked}
  {#await import('./pages/public/TrackPage.svelte') then page}{#key tracked}<page.default token={tracked} />{/key}{/await}
{:else}
  <Site />
{/if}
