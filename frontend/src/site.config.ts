import { ChefHat, CookingPot, SunMedium, UtensilsCrossed } from '@lucide/svelte';
import type { Field, SiteConfig } from './site/types';
import CartButton from './site-blocks/CartButton.svelte';
import Checkout from './site-blocks/Checkout.svelte';
import Hero from './site-blocks/Hero.svelte';
import Kitchen from './site-blocks/Kitchen.svelte';
import Menu from './site-blocks/Menu.svelte';
import { shop } from './site-blocks/shop.svelte';

const eyebrow: Field = { type: 'text', key: 'eyebrow', label: 'Teks kecil di atas judul', hint: 'Boleh kosong.' };
const title: Field = { type: 'text', key: 'title', label: 'Judul', hint: 'Apit kata dengan *bintang* untuk menonjolkannya.' };
const text: Field = { type: 'textarea', key: 'text', label: 'Penjelasan' };
const ORDER = '#aksi:pesan';

/**
 * Everything this app adds to the page builder: its own blocks, colors, pictures, and the page
 * visitors see before the owner publishes one. The folder src/site is shared and replaced on sync.
 */
const config: SiteConfig = {
  rootClass: 'pub-dapura',
  brandIcon: UtensilsCrossed,
  staffLabel: 'Masuk dapur',
  overlay: Checkout,
  headerAction: CartButton,
  palettes: [{ id: 'dapura', name: 'Dapura', bg: '#fdfaf4', surface: '#ffffff', soft: '#f8f2e8', ink: '#2b1c12', muted: '#6c594b', line: '#e5dccd', primary: '#c2411c', secondary: '#2c5d3d', dark: '#2b1c12' }],
  fonts: [{ id: 'dapura', name: 'Dapura', display: '"Fraunces"', body: '"Figtree"', weight: 600 }],
  actions: [{ href: ORDER, name: 'Buka keranjang atau daftar menu', run: () => shop.checkout() }],
  photos: [
    { src: '/photos/hero-spread.webp', name: 'Hidangan rumahan dengan nasi ayam bakar dan jajan pasar' }, { src: '/photos/dapur.webp', name: 'Dapur sedang menyiapkan nasi box' },
    { src: '/photos/nasi-campur-bali.webp', name: 'Nasi campur Bali' }, { src: '/photos/nasi-ayam-bakar.webp', name: 'Nasi ayam bakar' }, { src: '/photos/mie-ayam-box.webp', name: 'Mie ayam box' },
    { src: '/photos/tampah-jajan-pasar.webp', name: 'Tampah jajan pasar' }, { src: '/photos/lapis-legit.webp', name: 'Lapis legit' }, { src: '/photos/pastel-ayam.webp', name: 'Pastel ayam' },
  ],
  blocks: [
    {
      type: 'dapura.hero', name: 'Pembuka dengan tanggal', about: 'Judul besar, pilihan tanggal, dan menu yang siap.', group: 'Utama', icon: SunMedium, component: Hero, single: true,
      variants: [['kanan', 'Foto kanan'], ['kiri', 'Foto kiri'], ['tengah', 'Foto di bawah'], ['foto', 'Latar foto']],
      fields: [
        { ...eyebrow, hint: 'Nama kota ditambahkan otomatis.' }, title, { type: 'toggle', key: 'tagline', label: 'Awali penjelasan dengan slogan usaha' }, text, { type: 'image', key: 'image', label: 'Foto' },
        { type: 'text', key: 'when', label: 'Teks di atas tombol' }, { type: 'toggle', key: 'dates', label: 'Tampilkan dua tanggal terdekat' }, { type: 'text', key: 'button', label: 'Teks tombol' },
        { type: 'toggle', key: 'featured', label: 'Tampilkan menu yang siap di atas foto', only: ['', 'kanan', 'kiri', 'tengah'] }, { type: 'toggle', key: 'price', label: 'Tampilkan harga termurah' },
        { type: 'list', key: 'points', label: 'Poin singkat', noun: 'poin', title: 'value', max: 4, blank: { value: 'Poin baru', label: 'Keterangan' }, item: [{ type: 'text', key: 'value', label: 'Isi' }, { type: 'text', key: 'label', label: 'Keterangan' }] },
      ],
      blank: {
        eyebrow: 'Pre-order harian', title: 'Masakan rumah hangat, *dimasak di hari* yang Anda pilih.', tagline: true,
        text: 'Cek sisa porsi langsung per tanggal, kirim pesanan, dan kami siapkan tepat waktu.', image: '/photos/hero-spread.webp',
        when: 'Mau untuk kapan?', dates: true, button: 'Pilih tanggal', featured: true, price: true,
        points: [{ value: 'Kuota Harian', label: 'Sisa porsi terlihat jelas' }, { value: 'Tanpa DP Dulu', label: 'Konfirmasi via WhatsApp' }],
      },
      presets: [{ name: 'Foto kanan' }, { name: 'Latar foto', variant: 'foto', tone: 'dark', space: 'lega' }, { name: 'Foto di bawah', variant: 'tengah', tone: 'soft' }],
    },
    {
      type: 'dapura.menu', name: 'Menu & keranjang', about: 'Pilih tanggal, menu, dan kirim pesanan.', group: 'Jualan', icon: CookingPot, component: Menu, single: true, required: true, nav: 'Menu Harian',
      variants: [['kartu', 'Kartu foto'], ['daftar', 'Daftar ringkas']], fields: [eyebrow, text],
      blank: { eyebrow: 'Jadwal & Menu', text: '' },
    },
    {
      type: 'dapura.dapur', name: 'Lokasi dapur', about: 'Foto dapur dengan alamat tiap cabang.', group: 'Kontak', icon: ChefHat, component: Kitchen, nav: 'Lokasi Dapur',
      variants: [['kiri', 'Foto kiri'], ['kanan', 'Foto kanan']],
      fields: [eyebrow, title, { ...text, hint: 'Kosongkan untuk memakai deskripsi usaha dari Pengaturan.' }, { type: 'image', key: 'image', label: 'Foto' }, { type: 'link', key: 'cta', label: 'Tombol' }],
      blank: { eyebrow: 'Lokasi Dapur', title: 'Ambil hangat langsung dari dapur kami.', text: '', image: '/photos/dapur.webp', cta: { label: 'Tanya lewat WhatsApp', href: 'wa:Halo, saya mau tanya soal pre-order.' } },
      presets: [{ name: 'Foto kiri', tone: 'second' }, { name: 'Foto kanan', variant: 'kanan', tone: 'soft' }],
    },
  ],
  template: {
    id: 'bawaan',
    name: 'Bawaan Dapura',
    about: 'Susunan awal aplikasi ini.',
    doc: {
      theme: { palette: 'dapura', fonts: 'dapura', corner: 'bulat', emphasis: 'miring' },
      header: { cta: { label: 'Pesan', href: ORDER } },
      blocks: [
        { type: 'dapura.hero', id: 'awal' },
        { type: 'dapura.menu', id: 'menu', nav: 'Menu Harian', tone: 'soft' },
        {
          type: 'langkah', id: 'cara', nav: 'Cara Pesan',
          props: {
            title: 'Tiga langkah mudah dari layar ke meja makan.',
            items: [
              { title: 'Pilih tanggal & menu', text: 'Sisa porsi tiap menu mengikuti jadwal masak harian. Masukkan jumlah, nama, dan nomor WhatsApp Anda.' },
              { title: 'Konfirmasi via WhatsApp', text: 'Tim dapur memastikan jadwal, ongkos kirim bila diantar, dan kebutuhan DP. Tidak perlu transfer sebelum disepakati.' },
              { title: 'Dimasak segar & diantar', text: 'Pantau status pesanan dari tautan khusus. Pelunasan bisa tunai atau transfer saat pesanan diterima.' },
            ],
          },
        },
        { type: 'dapura.dapur', id: 'dapur', nav: 'Lokasi Dapur', tone: 'second' },
      ],
    },
  },
};

export default config;
