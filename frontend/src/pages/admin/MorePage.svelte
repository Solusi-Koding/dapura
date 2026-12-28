<script lang="ts">
  import { BookOpen, ExternalLink, LogOut, Package, PanelsTopLeft, Settings, UtensilsCrossed, Wallet } from '@lucide/svelte';
  import { menuGroups } from '../../lib/menu';
  import { link, navigate } from '../../lib/router.svelte';
  import { logout, session } from '../../lib/session.svelte';
  import { notifyError } from '../../lib/toast.svelte';

  /** Already one tap away in the bottom bar. */
  const inBar = ['/admin', '/admin/orders', '/admin/shopping'];
  const groups = $derived(menuGroups().map((g) => ({ ...g, items: g.items.filter((i) => !inBar.includes(i.href)) })).filter((g) => g.items.length));

  async function leave() {
    try {
      await logout();
      navigate('/admin/login', true);
    } catch (err) {
      notifyError(err);
    }
  }
</script>

<div class="mx-auto grid max-w-xl grid-cols-1 gap-4">
  <div>
    <h1 class="text-2xl md:text-3xl">Lainnya</h1>
    <p class="mt-0.5 text-sm text-muted">Masuk sebagai {session.user?.name}</p>
  </div>
  {#each groups as g (g.title)}
    <div class="grid gap-2">
      <h2 class="text-lg">{g.title}</h2>
      <ul class="card divide-y divide-line overflow-hidden">
        {#each g.items as l (l.href)}
          {const Icon = $derived(l.icon)}
          <li>
            <a class="flex min-h-14 items-center gap-3.5 px-4 py-3 hover:bg-canvas" href={l.href} onclick={(e) => link(e, l.href)}>
              <span class="grid size-9 shrink-0 place-items-center rounded-lg bg-leaf-soft text-leaf"><Icon class="size-4" aria-hidden="true" /></span>
              <span>
                <span class="block text-sm font-semibold">{l.label}</span>
                <span class="block text-xs text-muted">{l.hint}</span>
              </span>
            </a>
          </li>
        {/each}
      </ul>
    </div>
  {/each}
  <ul class="card divide-y divide-line overflow-hidden">
    <li>
      <a class="flex min-h-14 items-center gap-3.5 px-4 py-3 text-sm font-semibold hover:bg-canvas" href="/">
        <span class="grid size-9 shrink-0 place-items-center rounded-lg bg-canvas text-ink"><ExternalLink class="size-4" aria-hidden="true" /></span>
        Halaman pelanggan
      </a>
    </li>
  </ul>
  <button type="button" class="btn justify-center text-bad" onclick={leave}>
    <LogOut class="size-4" aria-hidden="true" />
    Keluar
  </button>
</div>
