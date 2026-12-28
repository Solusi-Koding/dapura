import { api, query } from '../lib/api';
import { today } from '../lib/format';
import { addDays, requestKey } from '../lib/kitchen';
import { site } from '../site/state.svelte';

export interface Item {
  id: number; name: string; category: string; description: string; photo: string;
  price: number; min_order: number; lead_days?: number; left: number | null; available: boolean; reason: string; reason_code?: 'lead_time' | 'full' | '';
}

export const days = Array.from({ length: 21 }, (_, i) => addDays(today(), i));

/** Date, menu, and cart shared by the landing page sections, the header button, and the order form. */
class Shop {
  date = $state(days[1]);
  branchId = $state(0);
  category = $state('Semua');
  items = $state<Item[]>([]);
  loading = $state(true);
  error = $state('');
  cart = $state<Record<number, number>>({});
  open = $state(false);
  key = requestKey();

  categories = $derived(['Semua', ...new Set(this.items.map((i) => i.category).filter(Boolean))]);
  visible = $derived(this.category === 'Semua' ? this.items : this.items.filter((i) => i.category === this.category));
  chosen = $derived(this.items.filter((i) => this.cart[i.id] > 0));
  orderable = $derived(this.chosen.filter((i) => !this.blockedItem(i)));
  portions = $derived(this.orderable.reduce((sum, i) => sum + this.cart[i.id], 0));
  total = $derived(this.orderable.reduce((sum, i) => sum + i.price * this.cart[i.id], 0));
  blocked = $derived(this.chosen.length - this.orderable.length);
  featured = $derived(this.items.find((i) => i.available) ?? this.items[0]);
  lowest = $derived(this.items.length ? Math.min(...this.items.map((i) => i.price)) : null);

  #started = false;
  #request = 0;

  blockedItem(i: Item) {
    return !i.available || (i.left != null && this.cart[i.id] > i.left);
  }

  start() {
    if (this.#started) return;
    this.#started = true;
    this.load();
  }

  async load() {
    // Tapping through dates quickly must not end on an older answer.
    const request = ++this.#request;
    this.loading = true;
    this.error = '';
    try {
      const res = await api.get<{ menu: Item[]; branch_id: number }>(`/api/public/menu${query({ date: this.date, branch_id: this.branchId || undefined, v: request })}`);
      if (request !== this.#request) return;
      this.items = res.menu;
      this.branchId ||= res.branch_id;
    } catch (err) {
      if (request === this.#request) this.error = err instanceof Error ? err.message : 'Menu gagal dimuat.';
    } finally {
      if (request === this.#request) this.loading = false;
    }
  }

  setDate(date: string) {
    if (date === this.date) return;
    this.date = date;
    this.load();
  }

  setBranch(id: number) {
    if (id === this.branchId) return;
    this.branchId = id;
    this.load();
  }

  setQty(item: Item, qty: number) {
    this.cart = { ...this.cart, [item.id]: qty };
  }

  toFirstDate(item: Item) {
    const lead = item.lead_days && item.lead_days > 0 ? item.lead_days : 2;
    this.setDate(days[Math.min(lead, days.length - 1)]);
  }

  checkout() {
    if (this.chosen.length) this.open = true;
    else this.showMenu();
  }

  showMenu(date?: string) {
    if (date) this.setDate(date);
    document.querySelector('[data-menu]')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }

  clear() {
    this.cart = {};
    this.key = requestKey();
    this.open = false;
  }
}

export const shop = new Shop();
export const kitchens = () => site.branches;
