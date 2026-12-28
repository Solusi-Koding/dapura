# Dapura

Self-hosted pre-order app for Indonesian home kitchens, small caterers, cake makers, and frozen food sellers who take orders on WhatsApp. Customers pick a date, see what is still available, and send an order. The kitchen sees what to cook, what goes out when, what to buy, who has not paid, and whether each menu item still makes money.

Built with [Laravel for Go](https://github.com/laravel/go) v0.7.0, Svelte 5, Tailwind CSS 4, and SQLite, and released as one binary with the frontend inside. The UI is in Indonesian.

**[Live demo](https://dapura.solusikoding.com)**. To see the admin side, sign in at [/admin](https://dapura.solusikoding.com/admin) with `owner@dapura.test` and password `umkm2026`. Demo data is reset every night.

| Storefront | Daily schedule |
|---|---|
| ![Storefront with the next delivery dates and a dish that is still available](./docs/media/landing.png) | ![Week strip, cooking list, outgoing orders by time, and unpaid bills](./docs/media/schedule.png) |

| Order form on a phone | Books |
|---|---|
| ![New order form with menu steppers](./docs/media/order-phone.png) | ![Profit and loss statement](./docs/media/books.png) |

Screenshots show the seeded demo data (`make setup`). Photo sources are listed in [docs/photo-credits.md](./docs/photo-credits.md).

## Features

- **Storefront** (`/`): menu for a chosen date with portions left, lead time and minimum order, cart, order request that opens WhatsApp with a summary.
- **Landing page editor** (`/admin/site`): the owner rearranges sections and changes text, photos, colors, and fonts, with a draft, a live preview, and earlier versions.
- **Order status** (`/pesanan/<token>`): status, amount still owed, and bank details behind a random 128-bit link.
- **Schedule** (`/admin`): seven-day strip, cooking list, outgoing orders by time, new web orders, unpaid bills.
- **Orders**: delivery or pickup, delivery fee, discount, down payment, notes. Statuses move one step at a time. Orders that break lead time, minimum order, or daily capacity are refused unless the owner records a reason.
- **Production**: cooking an order deducts ingredients once and moves their cost to work in process, then to finished goods, then to cost of goods sold on delivery. Cancelling after cooking books a loss.
- **Shopping list**: recipe needs minus stock, rounded up to purchase units, tick while shopping, turn into a purchase, share to WhatsApp.
- **Ingredients**: purchase and recipe units, stock per branch at moving-average cost, expiry dates, low stock, waste, stock count, transfer between branches, purchases on cash or credit.
- **Menu**: photo, recipe per batch plus per-portion packaging, labour cost, cost and margin per portion, minimum price for the target margin.
- **Money**: payments by cash or bank/QRIS, receivables with due dates, unpaid labour, and double-entry books per branch and combined.
- **PDF**: 80 mm receipt with a QR code to the order status, 80 x 50 mm order labels, A4 production sheet.
- **Roles**: `owner`, `branch_admin`, `staff`. Staff only see and write their own branch.

## Quick start

Needs Go 1.27.5+ and Node.js 22.12+.

```bash
npm ci --prefix frontend
make setup          # .env, migrations, and demo data
make build
cd backend && ../dist/dapura serve
```

Open `http://localhost:8000`.

## Local development

```bash
make dev-backend    # http://localhost:8000
make dev-frontend   # http://localhost:5173, proxies /api
make test && make build
```

### Demo accounts

All use the password `umkm2026`.

| Role | Email |
|---|---|
| Owner | `owner@dapura.test` |
| Branch admin | `admin@dapura.test` |
| Staff | `staf@dapura.test` |

The "fill demo account" button on the login page appears only when `DEMO_RESET=true`.

## Production

`db:seed` adds demo accounts with a public password. For a real business, run this instead:

```bash
./dapura migrate --force
OWNER_EMAIL=you@example.com OWNER_PASSWORD='...' BUSINESS_NAME='...' ./dapura app:install
./dapura serve
```

Then fill in the WhatsApp number and bank account under Pengaturan, and add ingredients and menu items.

Menu photos you upload are stored in `storage/uploads/menu`. The in-app database backup does not include them, so back up that folder too.

## Limits

- No payment gateway, marketplace sync, or customer accounts.
- A recorded purchase cannot be voided. Correct the stock with a stock count.

## Security

See [SECURITY.md](./SECURITY.md).

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

[AGPL-3.0-or-later](./LICENSE)
