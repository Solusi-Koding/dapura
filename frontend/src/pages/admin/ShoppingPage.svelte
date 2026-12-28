<script lang="ts">
  import { query } from '../../lib/api';
  import { formatIDR, today } from '../../lib/format';
  import { resource } from '../../lib/fetch.svelte';
  import { addDays, dayMonth, formatQty, type Ingredient } from '../../lib/kitchen';
  import { activeBranches, canPickBranch, hasBranches, session } from '../../lib/session.svelte';
  import PurchaseModal from '../../components/PurchaseModal.svelte';
  import State from '../../components/State.svelte';

  interface Row { ingredient_id: number; name: string; unit: string; purchase_unit: string; pack_size: number; need: number; stock: number; buy: number; estimate: number }

  let from = $state(today());
  let to = $state(addDays(today(), 2));
  let buying = $state(false);
  const targetBranchId = $derived(session.branchId || session.user?.branch_id || activeBranches().find((b) => b.is_main)?.id || activeBranches()[0]?.id || 0);
  const list = resource<{ items: Row[]; branch_id: number }>(() => `/api/admin/shopping${query({ from, to, branch_id: targetBranchId })}`);
  const stock = resource<{ ingredients: Ingredient[] }>(() => '/api/admin/ingredients');
  const targetBranchName = $derived(session.branches.find((b) => b.id === (list.data?.branch_id || targetBranchId))?.name ?? '');

  const storeKey = $derived(`belanja:${list.data?.branch_id}:${from}:${to}`);
  let ticked = $state<number[]>([]);
  $effect(() => {
    try {
      ticked = JSON.parse(localStorage.getItem(storeKey) ?? '[]');
    } catch {
      ticked = [];
    }
  });
  function toggle(id: number) {
    ticked = ticked.includes(id) ? ticked.filter((t) => t !== id) : [...ticked, id];
    localStorage.setItem(storeKey, JSON.stringify(ticked));
  }

  const items = $derived(list.data?.items ?? []);
  const picked = $derived(items.filter((i) => ticked.includes(i.ingredient_id)));
  const message = $derived([`Daftar belanja ${dayMonth(from)} sampai ${dayMonth(to)}:`, ...items.map((i) => `- ${i.name}: ${i.buy} ${i.purchase_unit}`)].join('\n'));
  const ranges = [['Hari ini', 0], ['Sampai besok', 1], ['3 hari', 2], ['Seminggu', 6]] as const;
</script>

<div class="mx-auto grid max-w-2xl gap-4 grid-cols-1">
  <h1 class="text-2xl md:text-3xl">Daftar belanja</h1>
  <div class="strip" role="group" aria-label="Rentang cepat">
    {#each ranges as [label, days] (label)}<button class="pill" aria-pressed={from === today() && to === addDays(today(), days)} onclick={() => { from = today(); to = addDays(today(), days); }}>{label}</button>{/each}
  </div>
  <div class="grid grid-cols-2 gap-3">
    <label class="field">Dari<input class="input" type="date" bind:value={from} max={to} /></label>
    <label class="field">Sampai<input class="input" type="date" bind:value={to} min={from} /></label>
  </div>
  <p class="text-sm text-muted">Kebutuhan pesanan yang belum dimasak, dikurangi stok yang ada.</p>
  {#if hasBranches() && targetBranchName}
    <p class="rounded-control border border-line bg-leaf-soft/60 px-3.5 py-2 text-sm text-ink">
      Dihitung untuk dapur <strong class="font-semibold text-leaf-deep">{targetBranchName}</strong>{#if canPickBranch() && session.branchId === 0}{' (cabang utama; ganti cabang di atas untuk dapur lain)'}{/if}.
    </p>
  {/if}
  <State loading={!list.data && list.loading} error={list.error} onRetry={list.reload} empty={list.data && items.length === 0 ? 'Stok cukup. Tidak ada yang perlu dibeli untuk tanggal ini.' : ''} />
  {#if items.length > 0}
    <ul class="card divide-y divide-line" aria-busy={list.loading}>
      {#each items as i (i.ingredient_id)}
        {const done = $derived(ticked.includes(i.ingredient_id))}
        <li>
          <label class="flex min-h-16 cursor-pointer items-center gap-4 px-4 py-2">
            <input type="checkbox" class="size-6 shrink-0 accent-(--color-leaf)" checked={done} onchange={() => toggle(i.ingredient_id)} />
            <span class={`min-w-0 flex-1 ${done ? 'text-muted line-through' : ''}`}><span class="block font-semibold">{i.name}</span><span class="block text-sm text-muted">Perlu {formatQty(i.need, i)}, ada {formatQty(i.stock, i)}</span></span>
            <span class="shrink-0 text-right"><span class="block font-display text-lg font-bold">{i.buy} {i.purchase_unit}</span><span class="money block text-sm text-muted">± {formatIDR(i.estimate)}</span></span>
          </label>
        </li>
      {/each}
    </ul>
    <p class="flex justify-between px-1 font-semibold"><span>Perkiraan belanja</span><span class="money">{formatIDR(items.reduce((s, i) => s + i.estimate, 0))}</span></p>
    <div class="grid gap-2 sm:grid-cols-2">
      <button class="btn btn-primary" disabled={picked.length === 0} onclick={() => (buying = true)}>Catat belanja ({picked.length} dicentang)</button>
      <a class="btn" target="_blank" rel="noopener" href={`https://wa.me/?text=${encodeURIComponent(message)}`}>Bagikan ke WhatsApp</a>
    </div>
  {/if}
</div>

{#if buying && stock.data && list.data}
  <PurchaseModal ingredients={stock.data.ingredients.filter((i) => i.is_active)} branch={list.data.branch_id} initial={picked.map((i) => ({ ingredient_id: i.ingredient_id, amount: i.buy, total: i.estimate }))}
    onClose={() => (buying = false)} onSaved={() => { buying = false; ticked = []; localStorage.removeItem(storeKey); list.reload(); }} />
{/if}
