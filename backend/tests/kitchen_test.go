package tests

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"dapura/services"
)

func scalar(t *testing.T, client *laraveltest.Client, query string, args ...any) int64 {
	t.Helper()
	row, err := db.SelectOne[struct {
		N int64 `db:"n"`
	}](client.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return row.N
}

// balance is debit minus credit of one account in one branch.
func balance(t *testing.T, client *laraveltest.Client, branchID int64, code string) int64 {
	t.Helper()
	return scalar(t, client, `SELECT COALESCE(SUM(l.debit - l.credit), 0) AS n FROM journal_lines l
		JOIN journal_entries e ON e.id = l.entry_id JOIN accounts a ON a.id = l.account_id WHERE e.branch_id = ? AND a.code = ?`, branchID, code)
}

func menuID(t *testing.T, client *laraveltest.Client, name string) int64 {
	return scalar(t, client, "SELECT id AS n FROM menu_items WHERE name LIKE ?", name+"%")
}

func ingredientID(t *testing.T, client *laraveltest.Client, name string) int64 {
	return scalar(t, client, "SELECT id AS n FROM ingredients WHERE name = ?", name)
}

type orderBody = map[string]any

func newOrder(t *testing.T, client *laraveltest.Client, key string, days int, menu, qty int64) orderBody {
	return orderBody{
		"branch_id": branch(t, client, "PST"), "customer_name": "Uji Coba", "phone": "6281200000099", "method": "delivery",
		"due_date": services.AddDays(services.Today(), days), "due_time": "10:00", "address": "Jalan Uji 1", "delivery_fee": 10000,
		"discount": 5000, "items": []map[string]any{{"menu_id": menu, "qty": qty}}, "request_key": key,
		"cash_account_id": account(t, client, "1101"),
	}
}

func created(t *testing.T, res *webtest.Response) int64 {
	t.Helper()
	res.AssertStatus(http.StatusCreated)
	return decode[struct{ ID int64 }](t, res.Body).ID
}

func refused(t *testing.T, res *webtest.Response, contains string) {
	t.Helper()
	res.AssertStatus(http.StatusUnprocessableEntity)
	if !strings.Contains(res.Body, contains) {
		t.Fatalf("want message containing %q, got %s", contains, res.Body)
	}
}

func TestSeededBooksBalancePerBranchAndCombined(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	main, second := branch(t, client, "PST"), branch(t, client, "CB2")
	for _, id := range []int64{0, main, second} {
		getReports(t, client, id)
	}
	if n := scalar(t, client, "SELECT COALESCE(SUM(value), 0) AS n FROM stocks"); n != balance(t, client, main, "1301")+balance(t, client, second, "1301") {
		t.Fatalf("stock value %d differs from the inventory account", n)
	}
	for _, code := range []string{"1302", "1303"} {
		status := map[string]string{"1302": "diproduksi", "1303": "siap"}[code]
		want := scalar(t, client, "SELECT COALESCE(SUM(i.cost), 0) AS n FROM order_items i JOIN orders o ON o.id = i.order_id WHERE o.status = ? AND o.branch_id = ?", status, main)
		if got := balance(t, client, main, code); got != want {
			t.Fatalf("account %s = %d, orders hold %d", code, got, want)
		}
	}
}

func TestOrderLifeCyclePostsToTheLedger(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	main := branch(t, client, "PST")
	nasi, beras := menuID(t, client, "Nasi Ayam Bakar"), ingredientID(t, client, "Beras")
	codes := []string{"1101", "1201", "1301", "1302", "1303", "2102", "2103", "4101", "4102", "4201", "5101"}
	before := map[string]int64{}
	for _, code := range codes {
		before[code] = balance(t, client, main, code)
	}
	delta := func(code string) int64 { return balance(t, client, main, code) - before[code] }
	stockBefore := scalar(t, client, "SELECT qty AS n FROM stocks WHERE branch_id = ? AND ingredient_id = ?", main, beras)

	body := newOrder(t, client, "life-1", 10, nasi, 16)
	body["down_payment"] = 200000
	id := created(t, client.PostJSON("/api/admin/orders", body))
	total := int64(16*28000 + 10000 - 5000)
	if delta("2102") != -200000 || delta("1101") != 200000 || delta("4101") != 0 {
		t.Fatalf("DP: deposit %d cash %d sales %d", delta("2102"), delta("1101"), delta("4101"))
	}
	if body := client.GetJSON(fmt.Sprintf("/api/admin/orders/%d", id)).AssertOK().Body; strings.Contains(body, `"branch_name":""`) || !strings.Contains(body, `"branch_name":"`) {
		t.Fatalf("order detail has no branch name: %s", body)
	}
	status := fmt.Sprintf("/api/admin/orders/%d/status", id)
	move := func(to string) *webtest.Response { return client.PostJSON(status, map[string]any{"to": to}) }
	refused(t, move("selesai"), "tidak bisa diubah")
	move("diproduksi").AssertStatus(http.StatusNoContent)
	used := stockBefore - scalar(t, client, "SELECT qty AS n FROM stocks WHERE branch_id = ? AND ingredient_id = ?", main, beras)
	if used != 2400 {
		t.Fatalf("rice used = %d g", used)
	}
	cost := scalar(t, client, "SELECT SUM(cost) AS n FROM order_items WHERE order_id = ?", id)
	if cost <= 0 || delta("1302") != cost || delta("2103") != -16*1500 || delta("1301") != -(cost-24000) {
		t.Fatalf("cooking: cost %d wip %d wages %d inventory %d", cost, delta("1302"), delta("2103"), delta("1301"))
	}
	refused(t, move("diproduksi"), "tidak bisa diubah")
	refused(t, client.PutJSON(fmt.Sprintf("/api/admin/orders/%d", id), newOrder(t, client, "x", 10, nasi, 25)), "tidak bisa diubah")
	move("siap").AssertStatus(http.StatusNoContent)
	if delta("1302") != 0 || delta("1303") != cost {
		t.Fatalf("ready: wip %d finished %d", delta("1302"), delta("1303"))
	}
	move("selesai").AssertStatus(http.StatusNoContent)
	if delta("2102") != 0 || delta("1201") != total-200000 || delta("4101") != -16*28000 || delta("4201") != -10000 || delta("4102") != 5000 || delta("5101") != cost || delta("1303") != 0 {
		t.Fatalf("delivery: deposit %d receivable %d sales %d fee %d cogs %d", delta("2102"), delta("1201"), delta("4101"), delta("4201"), delta("5101"))
	}

	payments := fmt.Sprintf("/api/admin/orders/%d/payments", id)
	pay := func(amount int64, key string) *webtest.Response {
		return client.PostJSON(payments, map[string]any{"amount": amount, "cash_account_id": account(t, client, "1101"), "request_key": key})
	}
	refused(t, pay(total, "over"), "melebihi sisa")
	pay(100000, "part").AssertStatus(http.StatusNoContent)
	refused(t, pay(100000, "part"), "sudah tersimpan")
	pay(total-300000, "rest").AssertStatus(http.StatusNoContent)
	if delta("1201") != 0 || delta("1101") != total {
		t.Fatalf("settled: receivable %d cash %d", delta("1201"), delta("1101"))
	}
	paymentID := scalar(t, client, "SELECT MAX(id) AS n FROM payments WHERE order_id = ?", id)
	void := fmt.Sprintf("/api/admin/payments/%d/void", paymentID)
	client.PostJSON(void, nil).AssertStatus(http.StatusNoContent)
	refused(t, client.PostJSON(void, nil), "sudah dibatalkan")
	if delta("1201") != total-300000 {
		t.Fatalf("after void: receivable %d", delta("1201"))
	}
	getReports(t, client, main)
}

func TestOrderRefusals(t *testing.T) {
	client := testClient(t)
	login(t, client, "admin@dapura.test")
	tumpeng := menuID(t, client, "Tampah")

	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "a", 1, tumpeng, 1)), "hari sebelumnya")
	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "b", 20, tumpeng, 7)), "Kapasitas")
	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "c", 20, menuID(t, client, "Nasi Ayam Bakar"), 5)), "minimal 10")
	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "d", -1, tumpeng, 1)), "Tanggal pesanan")
	over := newOrder(t, client, "e", 20, tumpeng, 1)
	over["down_payment"] = 9_000_000
	refused(t, client.PostJSON("/api/admin/orders", over), "DP melebihi")
	admin := newOrder(t, client, "f", 1, tumpeng, 1)
	admin["override_reason"] = "pelanggan lama"
	refused(t, client.PostJSON("/api/admin/orders", admin), "hari sebelumnya")

	ok := newOrder(t, client, "g", 20, tumpeng, 6)
	created(t, client.PostJSON("/api/admin/orders", ok))
	refused(t, client.PostJSON("/api/admin/orders", ok), "")
	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "h", 20, tumpeng, 1)), "tinggal 0")

	client.PostJSON("/api/auth/logout", nil)
	login(t, client, "owner@dapura.test")
	owner := newOrder(t, client, "i", 1, tumpeng, 1)
	refused(t, client.PostJSON("/api/admin/orders", owner), "hari sebelumnya")
	owner["override_reason"] = "bahan sudah siap"
	id := created(t, client.PostJSON("/api/admin/orders", owner))
	if n := scalar(t, client, "SELECT COUNT(*) AS n FROM orders WHERE id = ? AND override_reason = 'bahan sudah siap'", id); n != 1 {
		t.Fatal("override reason not stored")
	}
}

func TestCancellingBooksLossAndDeposit(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	main := branch(t, client, "PST")
	body := newOrder(t, client, "cancel-1", 10, menuID(t, client, "Mie Ayam"), 20)
	body["down_payment"] = 100000
	id := created(t, client.PostJSON("/api/admin/orders", body))
	status := fmt.Sprintf("/api/admin/orders/%d/status", id)
	client.PostJSON(status, map[string]any{"to": "diproduksi"}).AssertStatus(http.StatusNoContent)
	stock := scalar(t, client, "SELECT SUM(qty) AS n FROM stocks WHERE branch_id = ?", main)
	loss, deposit, cash := balance(t, client, main, "5102"), balance(t, client, main, "2102"), balance(t, client, main, "1101")
	cost := scalar(t, client, "SELECT SUM(cost) AS n FROM order_items WHERE order_id = ?", id)

	refused(t, client.PostJSON(status, map[string]any{"to": "dibatalkan"}), "alasan")
	refused(t, client.PostJSON(status, map[string]any{"to": "dibatalkan", "reason": "batal"}), "dikembalikan atau hangus")
	client.PostJSON(status, map[string]any{"to": "dibatalkan", "reason": "batal", "deposit": "refund", "cash_account_id": account(t, client, "1101")}).AssertStatus(http.StatusNoContent)
	if scalar(t, client, "SELECT SUM(qty) AS n FROM stocks WHERE branch_id = ?", main) != stock {
		t.Fatal("cancelling returned stock")
	}
	if balance(t, client, main, "5102")-loss != cost || balance(t, client, main, "2102")-deposit != 100000 || balance(t, client, main, "1101")-cash != -100000 {
		t.Fatal("loss or refund not booked")
	}
	refused(t, client.PostJSON(status, map[string]any{"to": "dikonfirmasi"}), "tidak bisa diubah")
	getReports(t, client, main)
}

func TestStockPurchaseWasteAdjustTransfer(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	main, second := branch(t, client, "PST"), branch(t, client, "CB2")
	beras := ingredientID(t, client, "Beras")
	qty := func(b int64) int64 {
		return scalar(t, client, "SELECT qty AS n FROM stocks WHERE branch_id = ? AND ingredient_id = ?", b, beras)
	}
	start := qty(main)
	purchase := map[string]any{"branch_id": main, "method": "payable", "items": []map[string]any{{"ingredient_id": beras, "qty": 5000, "total": 80000}}, "request_key": "buy-1"}
	payable := balance(t, client, main, "2101")
	id := created(t, client.PostJSON("/api/admin/purchases", purchase))
	refused(t, client.PostJSON("/api/admin/purchases", purchase), "sudah tersimpan")
	if qty(main) != start+5000 || balance(t, client, main, "2101")-payable != -80000 {
		t.Fatalf("purchase: qty %d", qty(main))
	}
	pay := fmt.Sprintf("/api/admin/purchases/%d/pay", id)
	refused(t, client.PostJSON(pay, map[string]any{"amount": 90000, "cash_account_id": account(t, client, "1102")}), "melebihi")
	client.PostJSON(pay, map[string]any{"amount": 80000, "cash_account_id": account(t, client, "1102")}).AssertStatus(http.StatusNoContent)
	refused(t, client.PostJSON(pay, map[string]any{"amount": 1, "cash_account_id": account(t, client, "1102")}), "melebihi")

	act := func(action string, body map[string]any) *webtest.Response {
		body["branch_id"] = main
		return client.PostJSON(fmt.Sprintf("/api/admin/ingredients/%d/%s", beras, action), body)
	}
	refused(t, act("waste", map[string]any{"qty": 10_000_000, "request_key": "w0"}), "tidak cukup")
	act("waste", map[string]any{"qty": 500, "request_key": "w1"}).AssertStatus(http.StatusNoContent)
	refused(t, act("waste", map[string]any{"qty": 500, "request_key": "w1"}), "sudah tersimpan")
	act("adjust", map[string]any{"qty": 1000, "request_key": "a1"}).AssertStatus(http.StatusNoContent)
	if qty(main) != 1000 {
		t.Fatalf("adjusted to %d", qty(main))
	}
	there := qty(second)
	act("transfer", map[string]any{"qty": 1000, "to_branch_id": second, "request_key": "t1"}).AssertStatus(http.StatusNoContent)
	if qty(main) != 0 || qty(second) != there+1000 {
		t.Fatalf("transfer: %d %d", qty(main), qty(second))
	}
	if v := scalar(t, client, "SELECT value AS n FROM stocks WHERE branch_id = ? AND ingredient_id = ?", main, beras); v != 0 {
		t.Fatalf("empty stock still worth %d", v)
	}
	for _, b := range []int64{0, main, second} {
		getReports(t, client, b)
	}
	owed := balance(t, client, main, "2103")
	wage := map[string]any{"branch_id": main, "cash_account_id": account(t, client, "1101"), "amount": -owed + 1, "request_key": "g1"}
	refused(t, client.PostJSON("/api/admin/wages", wage), "Melebihi upah")
	wage["amount"] = -owed
	client.PostJSON("/api/admin/wages", wage).AssertStatus(http.StatusNoContent)
}

func TestCookingWithoutStockIsRefused(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	id := created(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "big", 40, menuID(t, client, "Nasi Ayam Bakar"), 150)))
	entries := scalar(t, client, "SELECT COUNT(*) AS n FROM journal_entries")
	refused(t, client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/status", id), map[string]any{"to": "diproduksi"}), "tidak cukup")
	if scalar(t, client, "SELECT COUNT(*) AS n FROM journal_entries") != entries || scalar(t, client, "SELECT COUNT(*) AS n FROM stock_moves WHERE ref_id = ? AND kind = 'production'", id) != 0 {
		t.Fatal("refused cooking left records")
	}
	list := client.GetJSON(fmt.Sprintf("/api/admin/shopping?branch_id=%d&from=%s&to=%s", branch(t, client, "PST"), services.AddDays(services.Today(), 40), services.AddDays(services.Today(), 40)))
	list.AssertOK()
	if !strings.Contains(list.Body, "Beras") {
		t.Fatalf("shopping list misses rice: %s", list.Body)
	}
}

func TestBranchIsolation(t *testing.T) {
	client := testClient(t)
	main, second := branch(t, client, "PST"), branch(t, client, "CB2")
	foreignOrder := scalar(t, client, "SELECT MAX(id) AS n FROM orders WHERE branch_id = ?", main)
	foreignPayment := scalar(t, client, "SELECT MAX(id) AS n FROM payments WHERE branch_id = ?", main)
	foreignPurchase := scalar(t, client, "SELECT MAX(id) AS n FROM purchases WHERE branch_id = ?", main)
	login(t, client, "staf@dapura.test")

	for _, path := range []string{"", "/receipt.pdf", "/labels.pdf"} {
		client.GetJSON(fmt.Sprintf("/api/admin/orders/%d%s", foreignOrder, path)).AssertStatus(http.StatusForbidden)
	}
	client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/status", foreignOrder), map[string]any{"to": "siap"}).AssertStatus(http.StatusForbidden)
	client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/payments", foreignOrder), map[string]any{"amount": 1}).AssertStatus(http.StatusForbidden)
	client.PutJSON(fmt.Sprintf("/api/admin/orders/%d", foreignOrder), map[string]any{}).AssertStatus(http.StatusForbidden)
	client.PostJSON(fmt.Sprintf("/api/admin/payments/%d/void", foreignPayment), nil).AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/admin/menu", map[string]any{}).AssertStatus(http.StatusForbidden)

	for _, path := range []string{"orders?per_page=200", "purchases?per_page=200", "day?"} {
		res := client.GetJSON(fmt.Sprintf("/api/admin/%s&branch_id=%d", path, main))
		res.AssertOK()
		if strings.Contains(res.Body, fmt.Sprintf(`"branch_id":%d,`, main)) {
			t.Fatalf("staff saw the other branch on %s", path)
		}
	}
	// Writes are forced into the staff member's own branch.
	body := newOrder(t, client, "iso", 10, menuID(t, client, "Mie Ayam"), 15)
	body["branch_id"] = main
	id := created(t, client.PostJSON("/api/admin/orders", body))
	if scalar(t, client, "SELECT branch_id AS n FROM orders WHERE id = ?", id) != second {
		t.Fatal("staff wrote to another branch")
	}

	client.PostJSON("/api/auth/logout", nil)
	login(t, client, "admin@dapura.test")
	theirs := scalar(t, client, "SELECT MAX(id) AS n FROM purchases WHERE branch_id = ?", second)
	client.PostJSON(fmt.Sprintf("/api/admin/purchases/%d/pay", theirs), map[string]any{"amount": 1}).AssertStatus(http.StatusForbidden)
	_ = foreignPurchase
}

func TestPublicOrderAndTracking(t *testing.T) {
	client := testClient(t)
	snack := menuID(t, client, "Mie Ayam")
	due := services.AddDays(services.Today(), 8)
	menu := client.GetJSON("/api/public/menu?date=" + due)
	menu.AssertOK()
	if strings.Contains(menu.Body, "labour") || strings.Contains(menu.Body, "cost") {
		t.Fatalf("public menu leaks cost: %s", menu.Body)
	}

	body := map[string]any{"customer_name": "Tamu", "phone": "081200000055", "method": "pickup", "due_date": due, "due_time": "09:00",
		"items": []map[string]any{{"menu_id": snack, "qty": 20}}, "request_key": "pub-1", "note": "rahasia dapur",
		"delivery_fee": -1, "discount": 999999, "down_payment": 5000, "override_reason": "x"}
	res := client.PostJSON("/api/public/orders", body)
	res.AssertStatus(http.StatusCreated)
	out := decode[struct {
		Token string
		Total int64
	}](t, res.Body)
	if len(out.Token) != 32 || out.Total != 20*25000 {
		t.Fatalf("public order: %+v", out)
	}
	if scalar(t, client, "SELECT COUNT(*) AS n FROM orders WHERE token = ? AND status = 'baru' AND paid = 0 AND discount = 0", out.Token) != 1 {
		t.Fatal("visitor controlled a staff field")
	}
	refused(t, client.PostJSON("/api/public/orders", body), "sudah tersimpan")

	track := client.GetJSON("/api/public/orders/" + out.Token)
	track.AssertOK()
	for _, secret := range []string{"81200000055", "rahasia", "Tamu", "cost", "address"} {
		if strings.Contains(track.Body, secret) {
			t.Fatalf("tracking leaks %q: %s", secret, track.Body)
		}
	}
	client.GetJSON("/api/public/orders/1").AssertStatus(http.StatusNotFound)
	client.GetJSON("/api/public/orders/" + strings.Repeat("a", 32)).AssertStatus(http.StatusNotFound)
	client.Get("/api/public/media/go.mod").AssertStatus(http.StatusNotFound)

	body["request_key"], body["due_date"], body["due_time"] = "pub-2", services.Today(), "23:59"
	refused(t, client.PostJSON("/api/public/orders", body), "hari sebelumnya")
	body["request_key"], body["phone"] = "pub-3", "abc"
	refused(t, client.PostJSON("/api/public/orders", body), "WhatsApp")
	limited := false
	for i := range 12 {
		body["request_key"] = fmt.Sprint("flood", i)
		if client.PostJSON("/api/public/orders", body).Status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("public orders are not rate limited")
	}
}

func TestPDFsAndPhotoUpload(t *testing.T) {
	client := fileClient(t)
	login(t, client, "owner@dapura.test")
	id := scalar(t, client, "SELECT id AS n FROM orders WHERE status = 'diproduksi' LIMIT 1")
	for _, path := range []string{fmt.Sprintf("/api/admin/orders/%d/receipt.pdf", id), fmt.Sprintf("/api/admin/orders/%d/labels.pdf", id),
		fmt.Sprintf("/api/admin/production.pdf?branch_id=%d&date=%s", branch(t, client, "PST"), services.Today())} {
		res := client.Get(path)
		res.AssertOK()
		if !strings.HasPrefix(res.Body, "%PDF") {
			t.Fatalf("%s is not a PDF", path)
		}
	}

	t.Chdir(t.TempDir())
	upload := fmt.Sprintf("/api/admin/menu/%d/photo", menuID(t, client, "Lapis"))
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 1600, 900))); err != nil {
		t.Fatal(err)
	}
	refused(t, client.Upload(upload, nil, webtest.File{Field: "photo", Name: "x.jpg", Content: []byte("<html><script>1</script>")}), "JPG")
	res := client.Upload(upload, nil, webtest.File{Field: "photo", Name: "x.png", Content: picture.Bytes()})
	res.AssertOK()
	photo := client.Get(decode[struct{ Photo string }](t, res.Body).Photo)
	photo.AssertOK()
	if _, format, err := image.DecodeConfig(strings.NewReader(photo.Body)); err != nil || format != "jpeg" {
		t.Fatalf("stored photo: %s %v", format, err)
	}
}

func TestStaffCannotCancelPaidOrders(t *testing.T) {
	client := testClient(t)
	login(t, client, "staf@dapura.test")
	menu := menuID(t, client, "Mie Ayam")
	cancel := map[string]any{"to": "dibatalkan", "reason": "batal", "deposit": "refund", "cash_account_id": account(t, client, "1101")}
	paid := newOrder(t, client, "staff-paid", 10, menu, 20)
	paid["down_payment"] = 100000
	id := created(t, client.PostJSON("/api/admin/orders", paid))
	client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/status", id), cancel).AssertStatus(http.StatusForbidden)
	id = created(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "staff-unpaid", 10, menu, 20)))
	client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/status", id), cancel).AssertStatus(http.StatusNoContent)
}

func TestEditingKeepsTheAgreedPrice(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	menu := menuID(t, client, "Mie Ayam")
	body := newOrder(t, client, "agreed", 10, menu, 20)
	id := created(t, client.PostJSON("/api/admin/orders", body))
	total := scalar(t, client, "SELECT total AS n FROM orders WHERE id = ?", id)
	if _, err := db.Exec(client.Context(), "UPDATE menu_items SET price = price + 5000, is_active = 0 WHERE id = ?", menu); err != nil {
		t.Fatal(err)
	}
	body["note"] = "Antar lewat pintu samping"
	client.PutJSON(fmt.Sprintf("/api/admin/orders/%d", id), body).AssertStatus(http.StatusNoContent)
	if got := scalar(t, client, "SELECT total AS n FROM orders WHERE id = ?", id); got != total {
		t.Fatalf("total changed from %d to %d", total, got)
	}
	refused(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "gone", 10, menu, 20)), "tidak dijual")
}

func TestPhoneIsFoundHoweverItIsTyped(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	body := newOrder(t, client, "phone", 10, menuID(t, client, "Mie Ayam"), 20)
	body["phone"] = "+62 857-1111-2222"
	created(t, client.PostJSON("/api/admin/orders", body))
	res := client.GetJSON("/api/admin/orders?q=085711112222")
	res.AssertOK()
	if !strings.Contains(res.Body, "6285711112222") {
		t.Fatal("order not found by local phone format")
	}
}

func TestPublicOrderRefusesAnHourAlreadyPast(t *testing.T) {
	client := testClient(t)
	menu := menuID(t, client, "Mie Ayam")
	if _, err := db.Exec(client.Context(), "UPDATE menu_items SET lead_days = 0 WHERE id = ?", menu); err != nil {
		t.Fatal(err)
	}
	body := newOrder(t, client, "late", 0, menu, 20)
	body["due_time"] = "00:00"
	refused(t, client.PostJSON("/api/public/orders", body), "sudah lewat")
}

func TestP1BugFixes(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@dapura.test")
	main := branch(t, client, "PST")
	cash := account(t, client, "1101")
	bank := account(t, client, "1102")

	// 1. RecordCash rejects wrong direction and inactive accounts.
	for _, tc := range []struct {
		dir  string
		code string
	}{
		{"in", "6901"},
		{"in", "1501"},
		{"in", "3102"},
		{"out", "4901"},
		{"out", "3101"},
	} {
		refused(t, client.PostJSON("/api/admin/cash", map[string]any{
			"branch_id": main, "direction": tc.dir, "date": services.Today(),
			"account_id": account(t, client, tc.code), "cash_account_id": cash, "amount": 10000,
		}), "tidak cocok")
	}
	if _, err := db.Exec(client.Context(), "UPDATE accounts SET is_active = 0 WHERE code = '6106'"); err != nil {
		t.Fatal(err)
	}
	refused(t, client.PostJSON("/api/admin/cash", map[string]any{
		"branch_id": main, "direction": "out", "date": services.Today(),
		"account_id": account(t, client, "6106"), "cash_account_id": cash, "amount": 10000,
	}), "tidak aktif")

	// 2. PayPurchase idempotency via request_key.
	beras := ingredientID(t, client, "Beras")
	pid := created(t, client.PostJSON("/api/admin/purchases", map[string]any{
		"branch_id": main, "method": "payable",
		"items":       []map[string]any{{"ingredient_id": beras, "qty": 1000, "total": 20000}},
		"request_key": "idem-buy",
	}))
	payURL := fmt.Sprintf("/api/admin/purchases/%d/pay", pid)
	client.PostJSON(payURL, map[string]any{"amount": 10000, "cash_account_id": bank, "request_key": "pay-key-1"}).AssertStatus(http.StatusNoContent)
	refused(t, client.PostJSON(payURL, map[string]any{"amount": 10000, "cash_account_id": bank, "request_key": "pay-key-1"}), "sudah tersimpan")
	client.PostJSON(payURL, map[string]any{"amount": 10000, "cash_account_id": bank, "request_key": "pay-key-2"}).AssertStatus(http.StatusNoContent)
	refused(t, client.PostJSON(payURL, map[string]any{"amount": 10000, "cash_account_id": bank, "request_key": "pay-key-2"}), "sudah tersimpan")
	if got := scalar(t, client, "SELECT paid AS n FROM purchases WHERE id = ?", pid); got != 20000 {
		t.Fatalf("purchase paid = %d, want 20000", got)
	}

	// 3. ListIngredients returns earliest expiry among active FIFO batches and skips consumed batches.
	expIng, err := db.Table("ingredients").InsertGetID(client.Context(), db.Values{
		"name": "Uji Batch", "unit": "g", "purchase_unit": "kg", "pack_size": 1000, "min_stock": 0, "last_price": 10000, "is_active": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	earlyExp, lateExp, oldExp := services.AddDays(services.Today(), 2), services.AddDays(services.Today(), 15), services.AddDays(services.Today(), -10)
	if _, err := services.RecordPurchase(client.Context(), services.PurchaseInput{
		BranchID: main, Date: services.AddDays(services.Today(), -20), Method: "cash", CashAccountID: cash, RequestKey: "b0",
		Items: []services.PurchaseLine{{IngredientID: expIng, Qty: 1000, Total: 10000, ExpiryDate: oldExp}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := services.Waste(client.Context(), services.StockChange{BranchID: main, IngredientID: expIng, Qty: 1000, Date: services.AddDays(services.Today(), -15), RequestKey: "bw0"}); err != nil {
		t.Fatal(err)
	}
	if _, err := services.RecordPurchase(client.Context(), services.PurchaseInput{
		BranchID: main, Date: services.AddDays(services.Today(), -2), Method: "cash", CashAccountID: cash, RequestKey: "b1",
		Items: []services.PurchaseLine{{IngredientID: expIng, Qty: 500, Total: 5000, ExpiryDate: earlyExp}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := services.RecordPurchase(client.Context(), services.PurchaseInput{
		BranchID: main, Date: services.Today(), Method: "cash", CashAccountID: cash, RequestKey: "b2",
		Items: []services.PurchaseLine{{IngredientID: expIng, Qty: 500, Total: 5000, ExpiryDate: lateExp}},
	}); err != nil {
		t.Fatal(err)
	}
	ingRes := client.GetJSON(fmt.Sprintf("/api/admin/ingredients?branch_id=%d", main)).AssertOK()
	ingList := decode[struct {
		Ingredients []struct {
			ID     int64  `json:"id"`
			Expiry string `json:"expiry"`
		} `json:"ingredients"`
	}](t, ingRes.Body)
	for _, ing := range ingList.Ingredients {
		if ing.ID == expIng && ing.Expiry != earlyExp {
			t.Fatalf("expiry = %q, want earliest active %q", ing.Expiry, earlyExp)
		}
	}

	// 4. GetJournal returns reversed and VoidJournal rejects double void with 422.
	jid := created(t, client.PostJSON("/api/admin/journals", map[string]any{
		"branch_id": main, "date": services.Today(), "description": "Tes balik",
		"lines": []map[string]any{
			{"account_id": cash, "debit": 5000, "credit": 0},
			{"account_id": bank, "debit": 0, "credit": 5000},
		},
	}))
	jGet := client.GetJSON(fmt.Sprintf("/api/admin/journals/%d", jid)).AssertOK()
	if !strings.Contains(jGet.Body, `"reversed":false`) {
		t.Fatalf("expected reversed:false, got %s", jGet.Body)
	}
	client.PostJSON(fmt.Sprintf("/api/admin/journals/%d/void", jid), nil).AssertStatus(http.StatusNoContent)
	jGet2 := client.GetJSON(fmt.Sprintf("/api/admin/journals/%d", jid)).AssertOK()
	if !strings.Contains(jGet2.Body, `"reversed":true`) {
		t.Fatalf("expected reversed:true, got %s", jGet2.Body)
	}
	refused(t, client.PostJSON(fmt.Sprintf("/api/admin/journals/%d/void", jid), nil), "sudah dibatalkan")

	// 5. SettingsForm validation + UpdateUser existence & active branch check.
	client.PutJSON("/api/admin/settings", map[string]any{"business_name": "Dapura", "email": "bukan-email"}).AssertStatus(http.StatusUnprocessableEntity)
	client.PutJSON("/api/admin/settings", map[string]any{"business_name": "Dapura", "phone": strings.Repeat("1", 31)}).AssertStatus(http.StatusUnprocessableEntity)
	client.PutJSON("/api/admin/users/999999", map[string]any{"name": "X", "email": "x@dapura.test", "role": "staff", "branch_id": main, "is_active": true}).AssertStatus(http.StatusNotFound)
	inactiveBranch, err := db.Table("branches").InsertGetID(client.Context(), db.Values{"code": "OFF", "name": "Tutup", "is_main": false, "is_active": false})
	if err != nil {
		t.Fatal(err)
	}
	staffID := scalar(t, client, "SELECT id AS n FROM users WHERE email = 'staf@dapura.test'")
	refused(t, client.PutJSON(fmt.Sprintf("/api/admin/users/%d", staffID), map[string]any{
		"name": "Staf", "email": "staf@dapura.test", "role": "staff", "branch_id": inactiveBranch, "is_active": true,
	}), "Cabang tidak ditemukan")

	// 6. Public menu reason_code and admin menu except_order_id + past date passthrough.
	tampah := menuID(t, client, "Tampah")
	pubToday := client.GetJSON(fmt.Sprintf("/api/public/menu?date=%s&branch_id=%d", services.Today(), main)).AssertOK()
	if !strings.Contains(pubToday.Body, `"reason_code":"lead_time"`) {
		t.Fatalf("expected lead_time reason_code: %s", pubToday.Body)
	}
	due := services.AddDays(services.Today(), 25)
	oid := created(t, client.PostJSON("/api/admin/orders", newOrder(t, client, "cap-full", 25, tampah, 6)))
	pubFull := client.GetJSON(fmt.Sprintf("/api/public/menu?date=%s&branch_id=%d", due, main)).AssertOK()
	if !strings.Contains(pubFull.Body, `"reason_code":"full"`) {
		t.Fatalf("expected full reason_code: %s", pubFull.Body)
	}
	admWith := client.GetJSON(fmt.Sprintf("/api/admin/menu?date=%s&branch_id=%d", due, main)).AssertOK()
	admListWith := decode[struct {
		Menu []struct {
			ID   int64  `json:"id"`
			Left *int64 `json:"left"`
		} `json:"menu"`
	}](t, admWith.Body)
	for _, m := range admListWith.Menu {
		if m.ID == tampah && (m.Left == nil || *m.Left != 0) {
			t.Fatalf("admin menu left without except_order_id = %v, want 0", m.Left)
		}
	}
	admExcept := client.GetJSON(fmt.Sprintf("/api/admin/menu?date=%s&branch_id=%d&except_order_id=%d", due, main, oid)).AssertOK()
	admListExcept := decode[struct {
		Menu []struct {
			ID   int64  `json:"id"`
			Left *int64 `json:"left"`
		} `json:"menu"`
	}](t, admExcept.Body)
	for _, m := range admListExcept.Menu {
		if m.ID == tampah && (m.Left == nil || *m.Left != 6) {
			t.Fatalf("admin menu left with except_order_id = %v, want 6", m.Left)
		}
	}
	past := services.AddDays(services.Today(), -5)
	client.GetJSON(fmt.Sprintf("/api/admin/menu?date=%s&branch_id=%d", past, main)).AssertOK()
	client.GetJSON(fmt.Sprintf("/api/admin/menu?date=not-a-date&branch_id=%d", main)).AssertStatus(http.StatusUnprocessableEntity)

	// 7. Cancelled order exposes deposit_outcome.
	keepOrder := newOrder(t, client, "cancel-keep", 26, menuID(t, client, "Mie Ayam"), 15)
	keepOrder["down_payment"] = 75000
	keepID := created(t, client.PostJSON("/api/admin/orders", keepOrder))
	client.PostJSON(fmt.Sprintf("/api/admin/orders/%d/status", keepID), map[string]any{"to": "dibatalkan", "reason": "batal", "deposit": "keep"}).AssertStatus(http.StatusNoContent)
	detailKeep := client.GetJSON(fmt.Sprintf("/api/admin/orders/%d", keepID)).AssertOK()
	if !strings.Contains(detailKeep.Body, `"kind":"keep"`) || !strings.Contains(detailKeep.Body, `"amount":75000`) {
		t.Fatalf("expected deposit_outcome keep, got %s", detailKeep.Body)
	}
}
