<script lang="ts">
  import { api, query } from '../lib/api';
  import { formatIDR } from '../lib/format';
  import { resource } from '../lib/fetch.svelte';
  import { requestKey } from '../lib/kitchen';
  import { cashAccounts, defaultBranch, session } from '../lib/session.svelte';
  import { notify, notifyError } from '../lib/toast.svelte';
  import BranchSelect from './BranchSelect.svelte';
  import Modal from './Modal.svelte';
  import MoneyInput from './MoneyInput.svelte';

  let open = $state(false);
  let busy = $state(false);
  let form = $state({ branch_id: 0, cash_account_id: 0, amount: 0, request_key: '' });
  const owed = resource<{ owed: number }>(() => `/api/admin/wages${query({ branch_id: session.branchId })}`);

  function start() {
    form = { branch_id: session.branchId || defaultBranch(), cash_account_id: cashAccounts()[0]?.id ?? 0, amount: owed.data?.owed ?? 0, request_key: requestKey() };
    open = true;
  }
  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await api.post('/api/admin/wages', form);
      notify('Upah tercatat dibayar.');
      open = false;
      owed.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

{#if owed.data && owed.data.owed > 0}
  <div class="card flex flex-wrap items-center justify-between gap-3 p-4">
    <p>Upah masak belum dibayar <strong class="money">{formatIDR(owed.data.owed)}</strong></p>
    <button class="btn" onclick={start}>Bayar upah</button>
  </div>
{/if}
{#if open}
  <Modal title="Bayar upah masak" onClose={() => (open = false)}>
    <form class="grid gap-4" onsubmit={save}>
      <BranchSelect bind:value={form.branch_id} />
      <label class="field">Nominal<MoneyInput bind:value={form.amount} required /></label>
      <label class="field">Dibayar dari<select class="input" bind:value={form.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
