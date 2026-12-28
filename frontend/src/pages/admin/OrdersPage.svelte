<script lang="ts">
  import { query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { statusLabel, type Order } from '../../lib/kitchen';
  import { link } from '../../lib/router.svelte';
  import { hasBranches, session } from '../../lib/session.svelte';
  import Pagination from '../../components/Pagination.svelte';
  import State from '../../components/State.svelte';

  let filter = $state('');
  let search = $state('');
  let page = $state(1);
  const filters = [['', 'Semua'], ['baru', 'Baru'], ['dikonfirmasi', 'Dikonfirmasi'], ['diproduksi', 'Dimasak'], ['siap', 'Siap'], ['unpaid', 'Belum lunas'], ['selesai', 'Selesai'], ['dibatalkan', 'Batal']];
  const list = resource<{ orders: Order[]; meta: PageMeta }>(() => `/api/admin/orders${query({ status: filter === 'unpaid' ? '' : filter, unpaid: filter === 'unpaid' ? 1 : '', q: search, page, branch_id: session.branchId })}`);
</script>

<div class="grid gap-4 grid-cols-1">
  <h1 class="text-2xl md:text-3xl">Pesanan</h1>
  <input class="input max-w-md" type="search" placeholder="Cari nama, WA, atau no. pesanan" aria-label="Cari pesanan" oninput={(e) => { search = e.currentTarget.value; page = 1; }} />
  <div class="strip" role="group" aria-label="Saring status">
    {#each filters as [id, label] (id)}<button class="pill" aria-pressed={filter === id} onclick={() => { filter = id; page = 1; }}>{label}</button>{/each}
  </div>
  <State loading={!list.data && list.loading} error={list.error} onRetry={list.reload} empty={list.data && list.data.orders.length === 0 ? 'Belum ada pesanan di sini.' : ''} />
  {#if list.data && list.data.orders.length > 0}
    <ul class="card divide-y divide-line" aria-busy={list.loading}>
      {#each list.data.orders as o (o.id)}
        <li>
          <a class="grid grid-cols-[minmax(0,1fr)_auto] gap-3 p-4 hover:bg-canvas" href={`/admin/orders/${o.id}`} onclick={(e) => link(e, `/admin/orders/${o.id}`)}>
            <span class="min-w-0">
              <span class="block font-semibold">{o.customer_name}</span>
              <span class="block truncate text-sm text-muted">{o.items.map((i) => `${i.qty} ${i.name}`).join(', ')}</span>
              <span class="block text-sm text-muted">{formatDate(o.due_date)}, {o.due_time}{hasBranches() ? `, ${o.branch_name}` : ''}</span>
            </span>
            <span class="grid content-start justify-items-end gap-1">
              <span class="money font-semibold">{formatIDR(o.total)}</span>
              <span class={`tag ${o.status === 'baru' ? 'tag-warn' : ''}`}>{statusLabel[o.status]}</span>
              {#if o.total > o.paid && o.status !== 'dibatalkan'}<span class="text-xs font-semibold text-bad">Kurang {formatIDR(o.total - o.paid)}</span>{/if}
            </span>
          </a>
        </li>
      {/each}
    </ul>
    <Pagination meta={list.data.meta} onChange={(p) => (page = p)} />
  {/if}
</div>
