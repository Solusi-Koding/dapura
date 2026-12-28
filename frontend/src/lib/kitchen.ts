import { formatDate, formatIDR, today } from './format';

export interface OrderItem { id?: number; menu_id: number; name: string; price: number; qty: number; note: string }
export interface Order {
  id: number; branch_id: number; branch_name: string; number: string; token: string; customer_name: string; phone: string;
  method: 'delivery' | 'pickup'; order_date: string; due_date: string; due_time: string; address: string; note: string;
  delivery_fee: number; discount: number; subtotal: number; total: number; paid: number; pay_due_date: string;
  status: Status; source: string; override_reason: string; cancel_reason: string; items: OrderItem[];
}
export interface MenuItem {
  id: number; name: string; category: string; description: string; photo: string; storage_note: string; price: number; min_order: number;
  lead_days: number; batch_yield: number; labour_cost: number; target_margin: number; is_active: boolean;
  cost: number; margin: number; suggested_price: number; below_target: boolean;
  recipe: { ingredient_id: number; qty: number; per_portion: boolean }[]; capacities: Record<string, number>;
}
export interface Ingredient {
  id: number; name: string; unit: string; purchase_unit: string; pack_size: number; min_stock: number; last_price: number; prev_price: number;
  is_active: boolean; stock: number; value: number; low: boolean; expiry: string;
}

export interface DepositOutcome {
  kind: 'refund' | 'keep';
  amount: number;
  date: string;
  account_name: string;
}
export type Status = 'baru' | 'dikonfirmasi' | 'diproduksi' | 'siap' | 'selesai' | 'dibatalkan';

export const statusLabel: Record<Status, string> = {
  baru: 'Baru masuk', dikonfirmasi: 'Dikonfirmasi', diproduksi: 'Sedang dimasak', siap: 'Siap', selesai: 'Selesai', dibatalkan: 'Dibatalkan',
};
export const nextStep: Partial<Record<Status, { to: Status; label: string }>> = {
  baru: { to: 'dikonfirmasi', label: 'Konfirmasi' },
  dikonfirmasi: { to: 'diproduksi', label: 'Mulai masak' },
  diproduksi: { to: 'siap', label: 'Sudah matang' },
  siap: { to: 'selesai', label: 'Sudah diterima' },
};

export const addDays = (date: string, days: number) => new Date(Date.parse(`${date}T12:00:00Z`) + days * 86400000).toISOString().slice(0, 10);

export function dayName(date: string): string {
  if (date === today()) return 'Hari ini';
  if (date === addDays(today(), 1)) return 'Besok';
  return formatDate(date, { weekday: 'short' });
}
export const dayMonth = (date: string) => formatDate(date, { day: 'numeric', month: 'short' });
export const longDay = (date: string) => formatDate(date, { weekday: 'long', day: 'numeric', month: 'long' });

export function formatQty(qty: number, i: { unit: string; purchase_unit: string; pack_size: number }): string {
  if (i.pack_size > 1 && Math.abs(qty) >= i.pack_size) return `${(qty / i.pack_size).toLocaleString('id-ID', { maximumFractionDigits: 3 })} ${i.purchase_unit}`;
  return `${qty.toLocaleString('id-ID')} ${i.unit}`;
}

/** Sent with every create request so a double tap or retry is refused by the server. */
export const requestKey = () => `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;

export function orderMessage(o: Order, business: string, depositOutcome?: DepositOutcome | null): string {
  const lines = o.items.map((i) => `- ${i.qty} x ${i.name}${i.note ? ` (${i.note})` : ''}`);
  if (o.status === 'dibatalkan') {
    const dpLine = depositOutcome
      ? depositOutcome.kind === 'refund'
        ? `DP ${formatIDR(depositOutcome.amount)} dikembalikan dari ${depositOutcome.account_name} (${formatDate(depositOutcome.date)}).`
        : `DP ${formatIDR(depositOutcome.amount)} hangus sesuai ketentuan (${formatDate(depositOutcome.date)}).`
      : '';
    return [
      `Halo ${o.customer_name}, pesanan Anda di ${business} (${o.number}) telah dibatalkan.`,
      ...lines,
      o.cancel_reason ? `Alasan: ${o.cancel_reason}.` : '',
      dpLine,
      `Cek status: ${location.origin}/pesanan/${o.token}`,
    ].filter(Boolean).join('\n');
  }
  const rest = o.total - o.paid;
  return [
    `Halo ${o.customer_name}, ini pesanan Anda di ${business} (${o.number}).`,
    ...lines,
    `${o.method === 'delivery' ? 'Diantar' : 'Diambil'} ${longDay(o.due_date)} pukul ${o.due_time}.`,
    `Total ${formatIDR(o.total)}, ${rest > 0 ? `sisa bayar ${formatIDR(rest)}` : 'sudah lunas'}.`,
    `Cek status: ${location.origin}/pesanan/${o.token}`,
  ].join('\n');
}
