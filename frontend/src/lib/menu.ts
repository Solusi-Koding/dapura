import { BookOpen, CalendarDays, ClipboardList, Package, PanelsTopLeft, Settings, ShoppingCart, UtensilsCrossed, Wallet } from '@lucide/svelte';
import { isManager, isOwner } from './session.svelte';

/** The sidebar and the phone menu both read this list. Groups with nothing to show for a role are left out. */
export const menuGroups = () => [
  {
    title: 'Harian',
    items: [
      { href: '/admin', label: 'Jadwal', hint: 'Pesanan per tanggal kirim', icon: CalendarDays, show: true },
      { href: '/admin/orders', label: 'Pesanan', hint: 'Semua pesanan dan statusnya', icon: ClipboardList, show: true },
      { href: '/admin/shopping', label: 'Belanja', hint: 'Bahan yang perlu dibeli', icon: ShoppingCart, show: true },
    ].filter((i) => i.show),
  },
  {
    title: 'Dapur',
    items: [
      { href: '/admin/menu', label: 'Menu & harga', hint: 'Resep, modal, dan margin', icon: UtensilsCrossed, show: true },
      { href: '/admin/stock', label: 'Bahan & stok', hint: 'Belanja, terbuang, pindah cabang', icon: Package, show: true },
    ].filter((i) => i.show),
  },
  {
    title: 'Keuangan',
    items: [
      { href: '/admin/cash', label: 'Uang', hint: 'Biaya listrik, gas, upah', icon: Wallet, show: true },
      { href: '/admin/books', label: 'Pembukuan', hint: 'Laba rugi dan neraca', icon: BookOpen, show: isManager() },
    ].filter((i) => i.show),
  },
  {
    title: 'Kelola',
    items: [
      { href: '/admin/site', label: 'Halaman depan', hint: 'Tampilan, teks, dan foto untuk pengunjung', icon: PanelsTopLeft, show: isOwner() },
      { href: '/admin/settings', label: 'Pengaturan', hint: 'Usaha, rekening, cabang, pengguna', icon: Settings, show: isOwner() },
    ].filter((i) => i.show),
  },
].filter((g) => g.items.length);
