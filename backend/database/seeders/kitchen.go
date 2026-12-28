package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"dapura/models"
	"dapura/services"
)

type ingredientSeed struct {
	name, unit, buy string
	pack, price     int64
	newPrice        int64
	min, left       int64
}

var ingredientSeeds = []ingredientSeed{
	{"Beras", "g", "kg", 1000, 14500, 15200, 8000, 14000},
	{"Ayam potong", "g", "kg", 1000, 35000, 36500, 3000, 4500},
	{"Telur", "butir", "tray (30)", 30, 54000, 60000, 30, 24},
	{"Santan", "ml", "liter", 1000, 22000, 34000, 2000, 1500},
	{"Tepung terigu", "g", "kg", 1000, 12000, 12500, 2000, 5200},
	{"Tepung beras", "g", "kg", 1000, 15000, 16000, 1000, 2400},
	{"Gula pasir", "g", "kg", 1000, 17500, 18000, 1500, 3800},
	{"Margarin", "g", "kg", 1000, 38000, 45000, 500, 900},
	{"Minyak goreng", "ml", "liter", 1000, 18000, 19000, 2000, 6000},
	{"Cabai merah", "g", "kg", 1000, 55000, 68000, 500, 300},
	{"Bawang & bumbu", "g", "kg", 1000, 40000, 42000, 800, 2100},
	{"Tempe", "g", "kg", 1000, 18000, 18000, 500, 800},
	{"Susu cair", "ml", "liter", 1000, 19000, 20000, 500, 1600},
	{"Kotak nasi", "pcs", "pak (50)", 50, 80000, 85000, 50, 60},
	{"Tampah bambu", "pcs", "buah", 1, 15000, 15000, 2, 3},
	{"Dus kue", "pcs", "pak (25)", 25, 70000, 72000, 10, 18},
	{"Plastik vakum", "pcs", "pak (100)", 100, 95000, 98000, 30, 85},
}

type recipeSeed struct {
	ingredient string
	qty        int64
	perPortion bool
}

type menuSeed struct {
	name, category, description, photo, storage string
	price, minOrder                             int64
	lead                                        int
	yield, labour, target, capacity             int64
	recipe                                      []recipeSeed
}

var menuSeeds = []menuSeed{
	{"Nasi Ayam Bakar", "Nasi", "Nasi putih, ayam bakar bumbu rujak, tempe, sambal, lalapan.", "nasi-ayam-bakar", "Santap sebelum 5 jam sejak diterima.", 28000, 10, 1, 10, 1500, 35, 150, []recipeSeed{
		{"Beras", 1500, false}, {"Ayam potong", 2500, false}, {"Minyak goreng", 200, false}, {"Cabai merah", 150, false}, {"Bawang & bumbu", 200, false}, {"Tempe", 500, false}, {"Kotak nasi", 1, true}}},
	{"Tampah Jajan Pasar", "Kue", "Aneka jajan pasar dalam satu tampah, cukup untuk 15 orang.", "tampah-jajan-pasar", "Santap di hari yang sama.", 185000, 1, 2, 1, 30000, 35, 6, []recipeSeed{
		{"Tepung beras", 800, false}, {"Santan", 800, false}, {"Gula pasir", 400, false}, {"Tepung terigu", 300, false}, {"Telur", 5, false}, {"Tampah bambu", 1, true}}},
	{"Mie Ayam Bakso Box", "Mie", "Mie ayam dengan bakso, kuah dan sambal dipisah.", "mie-ayam-box", "Santap sebelum 3 jam sejak diterima.", 25000, 10, 1, 10, 1500, 35, 200, []recipeSeed{
		{"Tepung terigu", 1200, false}, {"Ayam potong", 1500, false}, {"Minyak goreng", 150, false}, {"Bawang & bumbu", 150, false}, {"Cabai merah", 100, false}, {"Kotak nasi", 1, true}}},
	{"Lapis Legit", "Kue", "Satu loyang 20 cm, dipanggang selapis demi selapis.", "lapis-legit", "Tahan 4 hari di suhu ruang, 2 minggu di kulkas.", 250000, 1, 2, 1, 50000, 35, 4, []recipeSeed{
		{"Telur", 40, false}, {"Margarin", 700, false}, {"Gula pasir", 400, false}, {"Tepung terigu", 150, false}, {"Susu cair", 100, false}, {"Dus kue", 1, true}}},
	{"Pastel Ayam isi 10", "Camilan", "Isi ayam dan sayur. Bisa diambil matang atau beku.", "pastel-ayam", "Matang santap hari ini. Beku tahan 1 bulan di freezer.", 40000, 2, 0, 10, 3000, 35, 40, []recipeSeed{
		{"Tepung terigu", 2000, false}, {"Telur", 15, false}, {"Margarin", 500, false}, {"Ayam potong", 1500, false}, {"Susu cair", 1000, false}, {"Minyak goreng", 500, false}, {"Plastik vakum", 1, true}}},
	{"Nasi Campur Bali", "Nasi", "Nasi, ayam suwir, sate lilit, telur, sambal matah.", "nasi-campur-bali", "Santap sebelum 5 jam sejak diterima.", 35000, 10, 1, 10, 2000, 35, 80, []recipeSeed{
		{"Beras", 1500, false}, {"Ayam potong", 1800, false}, {"Telur", 10, false}, {"Santan", 500, false}, {"Cabai merah", 200, false}, {"Bawang & bumbu", 250, false}, {"Minyak goreng", 200, false}, {"Kotak nasi", 1, true}}},
}

type plannedOrder struct {
	branch        int64
	day           int
	time, name    string
	phone         int
	method        string
	items         [][2]int64 // menu index, portions
	note, address string
	final         string
	paid          string // full, dp, none
}

var customers = []string{"Ibu Wulandari", "Pak Hendra Saputra", "Mbak Fitri", "Kantor Kelurahan Jatimulyo", "Bu Nur Aini", "Pak Agus Santoso", "Ibu Maya Kusuma", "SD Plus Al-Ikhlas", "Mas Rizky", "Bu Endang"}

func history(main, second int64) []plannedOrder {
	baskets := [][][2]int64{
		{{0, 30}}, {{2, 40}}, {{4, 4}, {5, 12}}, {{1, 1}, {3, 1}}, {{0, 20}, {2, 20}}, {{3, 1}}, {{5, 15}}, {{0, 50}}, {{4, 6}}, {{2, 30}, {1, 1}},
	}
	var out []plannedOrder
	n := 0
	for day := -30; day <= -1; day++ {
		for _, branch := range []int64{main, main, second} {
			if (n*7+day+40)%5 == 0 {
				n++
				continue
			}
			p := plannedOrder{branch: branch, day: day, time: []string{"09:00", "10:30", "12:00", "15:00"}[n%4], name: customers[n%len(customers)], phone: n%len(customers) + 2,
				method: []string{"delivery", "pickup"}[n%2], items: baskets[n%len(baskets)], final: services.StatusDone, paid: "full"}
			if day > -5 && n%3 == 0 {
				p.paid = "dp"
			}
			if day == -6 && branch == second {
				p.final = services.StatusCancelled
			}
			out = append(out, p)
			n++
		}
	}
	return out
}

func upcoming(main, second int64) []plannedOrder {
	return []plannedOrder{
		{branch: main, day: 0, time: "09:30", name: "Bu Nur Aini", phone: 6, method: "delivery", items: [][2]int64{{2, 45}}, address: "Jl. Candi Mendut 4", final: services.StatusReady, paid: "full"},
		{branch: main, day: 0, time: "11:00", name: "Kantor Kelurahan Jatimulyo", phone: 5, method: "delivery", items: [][2]int64{{0, 60}}, note: "Sambal dipisah", address: "Jl. Kendalsari Barat 2", final: services.StatusCooking, paid: "dp"},
		{branch: main, day: 0, time: "13:00", name: "Mbak Fitri", phone: 4, method: "pickup", items: [][2]int64{{4, 5}, {5, 12}}, final: services.StatusConfirmed, paid: "none"},
		{branch: main, day: 0, time: "16:30", name: "Ibu Maya Kusuma", phone: 8, method: "pickup", items: [][2]int64{{3, 2}}, note: "Potong kecil", final: services.StatusConfirmed, paid: "full"},
		{branch: second, day: 0, time: "10:00", name: "Pak Agus Santoso", phone: 7, method: "pickup", items: [][2]int64{{5, 10}}, final: services.StatusConfirmed, paid: "dp"},
		{branch: main, day: 1, time: "07:00", name: "SD Plus Al-Ikhlas", phone: 9, method: "delivery", items: [][2]int64{{2, 120}}, address: "Jl. Sudimoro 11", final: services.StatusConfirmed, paid: "dp"},
		{branch: main, day: 1, time: "11:30", name: "Pak Hendra Saputra", phone: 3, method: "delivery", items: [][2]int64{{0, 80}}, address: "Perum Griyashanta E-21", final: services.StatusConfirmed, paid: "dp"},
		{branch: second, day: 1, time: "12:00", name: "Bu Endang", phone: 11, method: "pickup", items: [][2]int64{{0, 25}}, final: services.StatusConfirmed, paid: "none"},
		{branch: main, day: 2, time: "17:00", name: "Ibu Wulandari", phone: 2, method: "delivery", items: [][2]int64{{1, 3}, {3, 2}}, note: "Tulisan: Selamat ulang tahun Dimas", address: "Jl. Bunga Andong 7", final: services.StatusConfirmed, paid: "dp"},
		{branch: main, day: 3, time: "10:00", name: "Mas Rizky", phone: 10, method: "pickup", items: [][2]int64{{2, 50}, {0, 40}}, final: services.StatusConfirmed, paid: "none"},
		{branch: main, day: 5, time: "12:00", name: "Bu Nur Aini", phone: 6, method: "delivery", items: [][2]int64{{0, 100}}, address: "Jl. Candi Mendut 4", final: services.StatusConfirmed, paid: "dp"},
		{branch: main, day: 2, time: "09:00", name: "Mbak Sinta", phone: 12, method: "pickup", items: [][2]int64{{4, 3}}, final: services.StatusNew, paid: "none"},
	}
}

func kitchen(ctx context.Context, main, second int64) error {
	today := services.Today()
	day := func(offset int) string { return services.AddDays(today, offset) }
	account := func(key string) (int64, error) {
		a, err := services.AccountByKey(ctx, key)
		return a.ID, err
	}
	cash, err := account(models.KeyCash)
	if err != nil {
		return err
	}
	bank, err := account(models.KeyBank)
	if err != nil {
		return err
	}
	capital, err := account(models.KeyCapital)
	if err != nil {
		return err
	}
	for _, branch := range []int64{main, second} {
		if _, err := services.RecordCash(ctx, services.CashInput{BranchID: branch, Direction: "in", Date: day(-33), AccountID: capital, CashAccountID: bank, Amount: 25_000_000, Description: "Modal awal dapur"}); err != nil {
			return err
		}
	}

	ids := map[string]int64{}
	for _, s := range ingredientSeeds {
		id, err := db.Table("ingredients").InsertGetID(ctx, db.Values{"name": s.name, "unit": s.unit, "purchase_unit": s.buy, "pack_size": s.pack, "min_stock": s.min, "last_price": s.price})
		if err != nil {
			return err
		}
		ids[s.name] = id
	}
	var menuIDs []int64
	for _, m := range menuSeeds {
		id, err := db.Table("menu_items").InsertGetID(ctx, db.Values{
			"name": m.name, "category": m.category, "description": m.description, "photo": "/photos/" + m.photo + ".webp", "storage_note": m.storage,
			"price": m.price, "min_order": m.minOrder, "lead_days": m.lead, "batch_yield": m.yield, "labour_cost": m.labour, "target_margin": m.target,
		})
		if err != nil {
			return err
		}
		menuIDs = append(menuIDs, id)
		for _, r := range m.recipe {
			if err := db.Table("recipe_lines").Insert(ctx, db.Values{"menu_id": id, "ingredient_id": ids[r.ingredient], "qty": r.qty, "per_portion": r.perPortion}); err != nil {
				return err
			}
		}
		for _, branch := range []int64{main, second} {
			capacity := m.capacity
			if branch == second {
				capacity = (capacity + 1) / 2
			}
			if err := db.Table("menu_capacities").Insert(ctx, db.Values{"menu_id": id, "branch_id": branch, "capacity": capacity}); err != nil {
				return err
			}
		}
	}

	past := history(main, second)
	orders := append(past, upcoming(main, second)...)

	// Buy exactly what gets cooked plus the stock we want left over.
	used := map[int64]map[string]int64{main: {}, second: {}}
	for _, p := range orders {
		if p.final == services.StatusConfirmed || p.final == services.StatusNew {
			continue
		}
		for _, item := range p.items {
			m := menuSeeds[item[0]]
			for _, r := range m.recipe {
				line := services.RecipeLine{Qty: r.qty, PerPortion: r.perPortion}
				used[p.branch][r.ingredient] += line.Need(item[1], m.yield)
			}
		}
	}
	for _, branch := range []int64{main, second} {
		var first, later []services.PurchaseLine
		for i, s := range ingredientSeeds {
			total := used[branch][s.name] + s.left
			if branch == second {
				total = used[branch][s.name] + s.left/2
			}
			early := total * 3 / 4
			if used[branch][s.name] > early {
				early = used[branch][s.name]
			}
			line := func(qty, price int64, expiry string) services.PurchaseLine {
				return services.PurchaseLine{IngredientID: ids[s.name], Qty: qty, Total: max(price*qty/s.pack, 1), ExpiryDate: expiry}
			}
			if early > 0 {
				first = append(first, line(early, s.price, ""))
			}
			if rest := total - early; rest > 0 {
				expiry := ""
				if i == 3 || i == 12 {
					expiry = day(3)
				}
				later = append(later, line(rest, s.newPrice, expiry))
			}
		}
		if _, err := services.RecordPurchase(ctx, services.PurchaseInput{BranchID: branch, Date: day(-32), Supplier: "Toko Sumber Rejeki", Method: "cash", CashAccountID: bank, Items: first}); err != nil {
			return fmt.Errorf("first purchase: %w", err)
		}
		method := "cash"
		if branch == main {
			method = "payable"
		}
		if _, err := services.RecordPurchase(ctx, services.PurchaseInput{BranchID: branch, Date: day(-9), Supplier: "Pasar Dinoyo, Pak Slamet", Method: method, CashAccountID: bank, Items: later}); err != nil {
			return fmt.Errorf("second purchase: %w", err)
		}
	}

	for i, p := range orders {
		placed := day(min(p.day-2, -1))
		if p.final == services.StatusNew {
			placed = today
		}
		in := services.OrderInput{
			BranchID: p.branch, CustomerName: p.name, Phone: fmt.Sprintf("62812000000%02d", p.phone), Method: p.method, DueDate: day(p.day), DueTime: p.time,
			Address: p.address, Note: p.note, Source: "staff", Today: placed,
		}
		if p.method == "delivery" {
			in.DeliveryFee = 15000
			if in.Address == "" {
				in.Address = "Jl. Soekarno Hatta, Malang"
			}
		}
		for _, item := range p.items {
			in.Items = append(in.Items, services.OrderLine{MenuID: menuIDs[item[0]], Qty: item[1]})
		}
		if p.final == services.StatusNew {
			in.Source = "public"
		}
		order, err := services.CreateOrder(ctx, in)
		if err != nil {
			return fmt.Errorf("order %d on day %d: %w", i, p.day, err)
		}
		method := cash
		if i%2 == 0 {
			method = bank
		}
		pay := func(amount int64, date string) error {
			return services.RecordPayment(ctx, services.PaymentInput{OrderID: order.ID, CashAccountID: method, Amount: amount, Date: date})
		}
		if p.paid != "none" {
			if err := pay(order.Total/2, placed); err != nil {
				return err
			}
		}
		step := func(to, date string) error {
			return services.MoveOrder(ctx, order.ID, services.MoveInput{To: to, Date: date, Reason: "Acara pelanggan ditunda", Deposit: "keep"})
		}
		when := day(min(p.day, 0))
		var path []string
		switch p.final {
		case services.StatusCooking:
			path = []string{services.StatusCooking}
		case services.StatusReady:
			path = []string{services.StatusCooking, services.StatusReady}
		case services.StatusDone:
			path = []string{services.StatusCooking, services.StatusReady, services.StatusDone}
		case services.StatusCancelled:
			path = []string{services.StatusCooking, services.StatusCancelled}
		}
		for _, to := range path {
			if err := step(to, when); err != nil {
				return fmt.Errorf("order %d to %s: %w", i, to, err)
			}
		}
		if p.paid == "full" && p.final != services.StatusCancelled {
			if err := pay(order.Total-order.Total/2, when); err != nil {
				return err
			}
		}
	}

	for _, branch := range []int64{main, second} {
		owed, err := services.WagesOwed(ctx, branch)
		if err != nil {
			return err
		}
		if err := services.PayWages(ctx, branch, bank, owed*3/4, day(-2), "", nil); err != nil {
			return err
		}
	}

	for _, expense := range []struct {
		code   string
		day    int
		amount int64
		note   string
	}{{"6103", -20, 420000, "Token listrik dan air"}, {"6103", -5, 385000, "Gas elpiji dan listrik"}, {"6104", -12, 180000, "Bensin antar pesanan"}, {"6102", -28, 1_200_000, "Sewa dapur bulan ini"}} {
		row, err := db.Table("accounts").Where("code", "=", expense.code).First[models.Account](ctx)
		if err != nil {
			return err
		}
		if _, err := services.RecordCash(ctx, services.CashInput{BranchID: main, Direction: "out", Date: day(expense.day), AccountID: row.ID, CashAccountID: bank, Amount: expense.amount, Description: expense.note}); err != nil {
			return err
		}
	}
	return nil
}
