package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"

	"dapura/models"
)

const (
	StatusNew       = "baru"
	StatusConfirmed = "dikonfirmasi"
	StatusCooking   = "diproduksi"
	StatusReady     = "siap"
	StatusDone      = "selesai"
	StatusCancelled = "dibatalkan"
)

var moves = map[string][]string{
	StatusNew:       {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusCooking, StatusCancelled},
	StatusCooking:   {StatusReady, StatusCancelled},
	StatusReady:     {StatusDone, StatusCancelled},
}

type Order struct {
	ID             int64   `db:"id" json:"id"`
	BranchID       int64   `db:"branch_id" json:"branch_id"`
	Number         string  `db:"number" json:"number"`
	Token          string  `db:"token" json:"token"`
	CustomerName   string  `db:"customer_name" json:"customer_name"`
	Phone          string  `db:"phone" json:"phone"`
	Method         string  `db:"method" json:"method"`
	OrderDate      string  `db:"order_date" json:"order_date"`
	DueDate        string  `db:"due_date" json:"due_date"`
	DueTime        string  `db:"due_time" json:"due_time"`
	Address        string  `db:"address" json:"address"`
	Note           string  `db:"note" json:"note"`
	DeliveryFee    int64   `db:"delivery_fee" json:"delivery_fee"`
	Discount       int64   `db:"discount" json:"discount"`
	Subtotal       int64   `db:"subtotal" json:"subtotal"`
	Total          int64   `db:"total" json:"total"`
	Paid           int64   `db:"paid" json:"paid"`
	PayDueDate     string  `db:"pay_due_date" json:"pay_due_date"`
	Status         string  `db:"status" json:"status"`
	Source         string  `db:"source" json:"source"`
	OverrideReason string  `db:"override_reason" json:"override_reason"`
	CancelReason   string  `db:"cancel_reason" json:"cancel_reason"`
	ProducedDate   string  `db:"produced_date" json:"produced_date"`
	DeliveredDate  string  `db:"delivered_date" json:"delivered_date"`
	CreatedBy      *int64  `db:"created_by" json:"-"`
	RequestKey     *string `db:"request_key" json:"-"`
}

type OrderItem struct {
	ID      int64  `db:"id" json:"id"`
	OrderID int64  `db:"order_id" json:"order_id"`
	MenuID  int64  `db:"menu_id" json:"menu_id"`
	Name    string `db:"name" json:"name"`
	Price   int64  `db:"price" json:"price"`
	Qty     int64  `db:"qty" json:"qty"`
	Note    string `db:"note" json:"note"`
	Cost    int64  `db:"cost" json:"-"`
}

type OrderLine struct {
	MenuID int64  `json:"menu_id"`
	Qty    int64  `json:"qty"`
	Note   string `json:"note"`
}

type OrderInput struct {
	BranchID       int64       `json:"branch_id"`
	CustomerName   string      `json:"customer_name"`
	Phone          string      `json:"phone"`
	Method         string      `json:"method"`
	DueDate        string      `json:"due_date"`
	DueTime        string      `json:"due_time"`
	Address        string      `json:"address"`
	Note           string      `json:"note"`
	DeliveryFee    int64       `json:"delivery_fee"`
	Discount       int64       `json:"discount"`
	PayDueDate     string      `json:"pay_due_date"`
	Items          []OrderLine `json:"items"`
	DownPayment    int64       `json:"down_payment"`
	CashAccountID  int64       `json:"cash_account_id"`
	OverrideReason string      `json:"override_reason"`
	RequestKey     string      `json:"request_key"`

	Source      string `json:"-"`
	Today       string `json:"-"`
	CanOverride bool   `json:"-"`
	UserID      *int64 `json:"-"`
}

// Phone stores numbers in the 62 form, so 0812 and +62 812 find the same customer.
func Phone(value string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, value)
	switch {
	case strings.HasPrefix(digits, "0"):
		return "62" + digits[1:]
	case strings.HasPrefix(digits, "8"):
		return "62" + digits
	}
	return digits
}

func (in *OrderInput) clean() error {
	in.CustomerName, in.Address = strings.TrimSpace(in.CustomerName), strings.TrimSpace(in.Address)
	in.Note, in.OverrideReason = strings.TrimSpace(in.Note), strings.TrimSpace(in.OverrideReason)
	in.Phone = strings.TrimSpace(in.Phone)
	if in.Today == "" {
		in.Today = Today()
	}
	long := func(s string, n int) bool { return utf8.RuneCountInString(s) > n }
	digits := 0
	for _, r := range in.Phone {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case !strings.ContainsRune("+-() ", r):
			return Problem("phone", "Nomor WhatsApp hanya boleh berisi angka.")
		}
	}
	switch {
	case in.CustomerName == "" || long(in.CustomerName, 80):
		return Problem("customer_name", "Isi nama pemesan (maksimal 80 huruf).")
	case digits < 9 || digits > 15:
		return Problem("phone", "Nomor WhatsApp tidak valid.")
	case in.Method != "delivery" && in.Method != "pickup":
		return Problem("method", "Pilih diantar atau diambil.")
	case !ValidDate(in.DueDate):
		return Problem("due_date", "Pilih tanggal pesanan.")
	case !validTime(in.DueTime):
		return Problem("due_time", "Isi jam, misalnya 10:00.")
	case in.Method == "delivery" && in.Address == "":
		return Problem("address", "Isi alamat pengantaran.")
	case long(in.Address, 300) || long(in.Note, 500) || long(in.OverrideReason, 200):
		return Problem("note", "Tulisan terlalu panjang.")
	case len(in.Items) == 0 || len(in.Items) > 30:
		return Problem("items", "Pilih minimal satu menu.")
	case in.DeliveryFee < 0 || in.DeliveryFee > 100_000_000 || in.Discount < 0 || in.DownPayment < 0:
		return Problem("delivery_fee", "Nominal tidak valid.")
	case in.PayDueDate != "" && !ValidDate(in.PayDueDate):
		return Problem("pay_due_date", "Tanggal jatuh tempo tidak valid.")
	}
	for _, line := range in.Items {
		if line.Qty <= 0 || line.Qty > 5000 || long(line.Note, 200) {
			return Problem("items", "Jumlah porsi atau catatan menu tidak valid.")
		}
	}
	if in.Method == "pickup" {
		in.DeliveryFee = 0
	}
	in.Phone = Phone(in.Phone)
	return nil
}

func validTime(s string) bool {
	_, err := time.Parse("15:04", s)
	return err == nil && len(s) == 5
}

func DaysBetween(from, to string) int {
	a, _ := time.Parse(DateLayout, from)
	b, _ := time.Parse(DateLayout, to)
	return int(b.Sub(a).Hours() / 24)
}

func AddDays(date string, days int) string {
	t, _ := time.Parse(DateLayout, date)
	return t.AddDate(0, 0, days).Format(DateLayout)
}

// Booked is the portions already promised per menu item on a date, ignoring one order.
func Booked(ctx context.Context, branchID int64, date string, exceptOrder int64) (map[int64]int64, error) {
	type row struct {
		MenuID int64 `db:"menu_id"`
		Qty    int64 `db:"qty"`
	}
	rows, err := db.Select[row](ctx, `
		SELECT i.menu_id, SUM(i.qty) AS qty FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE o.branch_id = ? AND o.due_date = ? AND o.status != ? AND o.id != ? GROUP BY i.menu_id`,
		branchID, date, StatusCancelled, exceptOrder)
	if err != nil {
		return nil, err
	}
	out := map[int64]int64{}
	for _, r := range rows {
		out[r.MenuID] = r.Qty
	}
	return out, nil
}

// Capacities is the daily portion limit per menu item; a missing or zero entry means no limit.
func Capacities(ctx context.Context, branchID int64) (map[int64]int64, error) {
	type row struct {
		MenuID   int64 `db:"menu_id"`
		Capacity int64 `db:"capacity"`
	}
	rows, err := db.Select[row](ctx, "SELECT menu_id, capacity FROM menu_capacities WHERE branch_id = ?", branchID)
	if err != nil {
		return nil, err
	}
	out := map[int64]int64{}
	for _, r := range rows {
		out[r.MenuID] = r.Capacity
	}
	return out, nil
}

// priceItems turns requested lines into priced items and reports the first lead-time,
// minimum-order, or capacity rule they break.
func priceItems(ctx context.Context, in OrderInput, exceptOrder int64) (items []OrderItem, subtotal int64, broken error, err error) {
	capacity, err := Capacities(ctx, in.BranchID)
	if err != nil {
		return nil, 0, nil, err
	}
	booked, err := Booked(ctx, in.BranchID, in.DueDate, exceptOrder)
	if err != nil {
		return nil, 0, nil, err
	}
	want := map[int64]int64{}
	for _, line := range in.Items {
		want[line.MenuID] += line.Qty
	}
	// Dishes already on the order keep the price the customer agreed to, even if the menu changed since.
	agreed := map[int64]int64{}
	if exceptOrder > 0 {
		existing, err := ItemsOf(ctx, exceptOrder)
		if err != nil {
			return nil, 0, nil, err
		}
		for _, item := range existing {
			agreed[item.MenuID] = item.Price
		}
	}
	for _, line := range in.Items {
		rows, err := db.Select[MenuItem](ctx, "SELECT * FROM menu_items WHERE id = ?", line.MenuID)
		if err != nil {
			return nil, 0, nil, err
		}
		price, kept := agreed[line.MenuID]
		if len(rows) == 0 || (!rows[0].IsActive && !kept) {
			return nil, 0, nil, Problem("items", "Salah satu menu sudah tidak dijual.")
		}
		menu := rows[0]
		if kept {
			menu.Price = price
		}
		items = append(items, OrderItem{MenuID: menu.ID, Name: menu.Name, Price: menu.Price, Qty: line.Qty, Note: strings.TrimSpace(line.Note)})
		subtotal += menu.Price * line.Qty
		if broken != nil {
			continue
		}
		switch limit := capacity[menu.ID]; {
		case DaysBetween(in.Today, in.DueDate) < menu.LeadDays:
			broken = Problem("due_date", "%s harus dipesan minimal %d hari sebelumnya.", menu.Name, menu.LeadDays)
		case want[menu.ID] < menu.MinOrder:
			broken = Problem("items", "%s minimal %d porsi.", menu.Name, menu.MinOrder)
		case limit > 0 && booked[menu.ID]+want[menu.ID] > limit:
			broken = Problem("items", "Kapasitas %s di tanggal itu tinggal %d porsi.", menu.Name, max(limit-booked[menu.ID], 0))
		}
	}
	return items, subtotal, broken, nil
}

func checkRules(broken error, in *OrderInput) error {
	if broken == nil {
		in.OverrideReason = ""
		return nil
	}
	if in.CanOverride && in.OverrideReason != "" {
		return nil
	}
	return broken
}

func newToken() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func (in OrderInput) values(subtotal int64) db.Values {
	return db.Values{
		"customer_name": in.CustomerName, "phone": in.Phone, "method": in.Method, "due_date": in.DueDate, "due_time": in.DueTime,
		"address": in.Address, "note": in.Note, "delivery_fee": in.DeliveryFee, "discount": in.Discount,
		"subtotal": subtotal, "total": subtotal + in.DeliveryFee - in.Discount, "pay_due_date": in.PayDueDate,
		"override_reason": in.OverrideReason,
	}
}

func saveItems(ctx context.Context, orderID int64, items []OrderItem) error {
	for _, item := range items {
		if err := db.Table("order_items").Insert(ctx, db.Values{"order_id": orderID, "menu_id": item.MenuID, "name": item.Name, "price": item.Price, "qty": item.Qty, "note": item.Note}); err != nil {
			return err
		}
	}
	return nil
}

func CreateOrder(ctx context.Context, in OrderInput) (Order, error) {
	if err := in.clean(); err != nil {
		return Order{}, err
	}
	if in.DueDate < in.Today || DaysBetween(in.Today, in.DueDate) > 120 {
		return Order{}, Problem("due_date", "Tanggal pesanan harus hari ini sampai 120 hari ke depan.")
	}
	if in.Source == "public" && in.DueDate == in.Today && in.DueTime <= time.Now().In(WIB).Format("15:04") {
		return Order{}, Problem("due_time", "Jam itu sudah lewat. Pilih jam lain atau tanggal berikutnya.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (Order, error) {
		// Taking the number first locks the database for writing, so two requests
		// cannot both pass the capacity check below.
		number, err := NextNumber(ctx, in.BranchID, "PO", in.Today)
		if err != nil {
			return Order{}, err
		}
		items, subtotal, broken, err := priceItems(ctx, in, 0)
		if err != nil {
			return Order{}, err
		}
		if err := checkRules(broken, &in); err != nil {
			return Order{}, err
		}
		values := in.values(subtotal)
		total := values["total"].(int64)
		if total < 0 {
			return Order{}, Problem("discount", "Diskon melebihi total pesanan.")
		}
		if in.DownPayment > total {
			return Order{}, Problem("down_payment", "DP melebihi total pesanan.")
		}
		status := StatusConfirmed
		if in.Source == "public" {
			status = StatusNew
		}
		for key, value := range (db.Values{"branch_id": in.BranchID, "number": number, "token": newToken(), "order_date": in.Today, "status": status, "source": in.Source, "created_by": in.UserID, "request_key": nullable(in.RequestKey)}) {
			values[key] = value
		}
		id, err := db.Table("orders").InsertGetID(ctx, values)
		if db.IsUniqueViolation(err) {
			return Order{}, errDouble
		}
		if err != nil {
			return Order{}, err
		}
		if err := saveItems(ctx, id, items); err != nil {
			return Order{}, err
		}
		if in.DownPayment > 0 {
			if err := RecordPayment(ctx, PaymentInput{OrderID: id, CashAccountID: in.CashAccountID, Amount: in.DownPayment, Date: in.Today, UserID: in.UserID}); err != nil {
				return Order{}, err
			}
		}
		return OrderByID(ctx, id)
	})
}

// UpdateOrder changes an order that has not been cooked yet.
func UpdateOrder(ctx context.Context, id int64, in OrderInput) error {
	if err := in.clean(); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "UPDATE orders SET id = id WHERE id = ?", id); err != nil {
			return err
		}
		order, err := OrderByID(ctx, id)
		if err != nil {
			return err
		}
		if order.Status != StatusNew && order.Status != StatusConfirmed {
			return Problem("status", "Pesanan yang sudah dimasak tidak bisa diubah.")
		}
		if in.DueDate != order.DueDate && in.DueDate < in.Today {
			return Problem("due_date", "Tanggal pesanan sudah lewat.")
		}
		in.BranchID = order.BranchID
		// Lead time counts from the day the customer ordered unless the date itself moves.
		if in.DueDate == order.DueDate {
			in.Today = order.OrderDate
		}
		items, subtotal, broken, err := priceItems(ctx, in, id)
		if err != nil {
			return err
		}
		if err := checkRules(broken, &in); err != nil {
			if order.OverrideReason == "" || in.DueDate != order.DueDate {
				return err
			}
			in.OverrideReason = order.OverrideReason
		}
		values := in.values(subtotal)
		total := values["total"].(int64)
		if total < 0 {
			return Problem("discount", "Diskon melebihi total pesanan.")
		}
		if total < order.Paid {
			return Problem("discount", "Total baru lebih kecil dari uang yang sudah dibayar. Batalkan pembayarannya dulu.")
		}
		if _, err := db.Table("orders").Where("id", "=", id).Update(ctx, values); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "DELETE FROM order_items WHERE order_id = ?", id); err != nil {
			return err
		}
		return saveItems(ctx, id, items)
	})
}

func OrderByID(ctx context.Context, id int64) (Order, error) {
	rows, err := db.Select[Order](ctx, "SELECT * FROM orders WHERE id = ?", id)
	if err != nil {
		return Order{}, err
	}
	if len(rows) == 0 {
		return Order{}, Problem("id", "Pesanan tidak ditemukan.")
	}
	return rows[0], nil
}

func ItemsOf(ctx context.Context, orderID int64) ([]OrderItem, error) {
	return db.Select[OrderItem](ctx, "SELECT * FROM order_items WHERE order_id = ? ORDER BY id", orderID)
}

type PaymentInput struct {
	OrderID, CashAccountID, Amount int64
	Date, RequestKey               string
	UserID                         *int64
}

func RecordPayment(ctx context.Context, in PaymentInput) error {
	if in.Amount <= 0 {
		return Problem("amount", "Nominal harus lebih dari 0.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "UPDATE orders SET id = id WHERE id = ?", in.OrderID); err != nil {
			return err
		}
		order, err := OrderByID(ctx, in.OrderID)
		if err != nil {
			return err
		}
		id, err := db.Table("payments").InsertGetID(ctx, db.Values{"order_id": order.ID, "branch_id": order.BranchID, "pay_date": in.Date, "cash_account_id": in.CashAccountID, "amount": in.Amount, "created_by": in.UserID, "request_key": nullable(in.RequestKey)})
		if db.IsUniqueViolation(err) {
			return errDouble
		}
		if err != nil {
			return err
		}
		if order.Status == StatusCancelled {
			return Problem("amount", "Pesanan sudah dibatalkan.")
		}
		if in.Amount > order.Total-order.Paid {
			return Problem("amount", "Pembayaran melebihi sisa tagihan.")
		}
		if _, err := db.Exec(ctx, "UPDATE orders SET paid = paid + ? WHERE id = ?", in.Amount, order.ID); err != nil {
			return err
		}
		key, label := models.KeyCustomerDeposit, "DP "
		if order.Status == StatusDone {
			key, label = models.KeyReceivable, "Pelunasan "
		}
		_, err = Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: label + order.Number, SourceType: "payment", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{DebitAccount(in.CashAccountID, in.Amount), Credit(key, in.Amount)}})
		return err
	})
}

type Payment struct {
	ID            int64  `db:"id" json:"id"`
	OrderID       int64  `db:"order_id" json:"order_id"`
	BranchID      int64  `db:"branch_id" json:"branch_id"`
	Date          string `db:"pay_date" json:"date"`
	CashAccountID int64  `db:"cash_account_id" json:"cash_account_id"`
	CashName      string `db:"cash_name" json:"cash_name"`
	Amount        int64  `db:"amount" json:"amount"`
	VoidedAt      string `db:"voided_at" json:"voided_at"`
}

func PaymentsOf(ctx context.Context, orderID int64) ([]Payment, error) {
	return db.Select[Payment](ctx, `SELECT p.id, p.order_id, p.branch_id, p.pay_date, p.cash_account_id, a.name AS cash_name, p.amount, p.voided_at
		FROM payments p JOIN accounts a ON a.id = p.cash_account_id WHERE p.order_id = ? ORDER BY p.id`, orderID)
}

// VoidPayment undoes a mistaken payment. After delivery the money had already settled the
// bill, so the customer owes it again instead of holding a deposit.
func VoidPayment(ctx context.Context, p Payment, userID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.Exec(ctx, "UPDATE payments SET voided_at = ? WHERE id = ? AND voided_at = ''", Today(), p.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return Problem("id", "Pembayaran ini sudah dibatalkan.")
		}
		order, err := OrderByID(ctx, p.OrderID)
		if err != nil {
			return err
		}
		if order.Status == StatusCancelled {
			return Problem("id", "Pesanan sudah dibatalkan.")
		}
		if _, err := db.Exec(ctx, "UPDATE orders SET paid = paid - ? WHERE id = ?", p.Amount, order.ID); err != nil {
			return err
		}
		key := models.KeyCustomerDeposit
		if order.Status == StatusDone {
			key = models.KeyReceivable
		}
		_, err = Post(ctx, Entry{BranchID: order.BranchID, Date: max(Today(), p.Date), Description: "Batal bayar " + order.Number, SourceType: "payment", SourceID: p.ID, Event: "voided", UserID: userID,
			Lines: []Line{Debit(key, p.Amount), CreditAccount(p.CashAccountID, p.Amount)}})
		return err
	})
}

type MoveInput struct {
	To   string `json:"to"`
	Date string `json:"-"`
	// Deposit is what happens to money already paid on cancellation: "refund" or "keep".
	Deposit       string `json:"deposit"`
	CashAccountID int64  `json:"cash_account_id"`
	Reason        string `json:"reason"`
	UserID        *int64 `json:"-"`
}

// MoveOrder advances an order one step and books what that step means.
func MoveOrder(ctx context.Context, id int64, in MoveInput) error {
	if in.Date == "" {
		in.Date = Today()
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "UPDATE orders SET id = id WHERE id = ?", id); err != nil {
			return err
		}
		order, err := OrderByID(ctx, id)
		if err != nil {
			return err
		}
		if !slices.Contains(moves[order.Status], in.To) {
			return Problem("status", "Pesanan berstatus %s tidak bisa diubah menjadi %s.", order.Status, in.To)
		}
		values := db.Values{"status": in.To}
		switch in.To {
		case StatusCooking:
			values["produced_date"] = in.Date
			err = cook(ctx, order, in)
		case StatusReady:
			err = finish(ctx, order, in)
		case StatusDone:
			values["delivered_date"] = in.Date
			if order.Paid < order.Total && order.PayDueDate == "" {
				values["pay_due_date"] = AddDays(in.Date, 7)
			}
			err = deliver(ctx, order, in)
		case StatusCancelled:
			values["cancel_reason"] = strings.TrimSpace(in.Reason)
			if order.Paid > 0 {
				values["paid"] = 0
			}
			err = cancel(ctx, order, in)
		}
		if err != nil {
			return err
		}
		_, err = db.Table("orders").Where("id", "=", id).Update(ctx, values)
		return err
	})
}

func orderCost(ctx context.Context, orderID int64) (int64, error) {
	items, err := ItemsOf(ctx, orderID)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, item := range items {
		total += item.Cost
	}
	return total, nil
}

func cook(ctx context.Context, order Order, in MoveInput) error {
	items, err := ItemsOf(ctx, order.ID)
	if err != nil {
		return err
	}
	recipes, err := Recipes(ctx)
	if err != nil {
		return err
	}
	var material, labour int64
	for _, item := range items {
		menu, err := db.SelectOne[MenuItem](ctx, "SELECT * FROM menu_items WHERE id = ?", item.MenuID)
		if err != nil {
			return err
		}
		var cost int64
		for _, line := range recipes[item.MenuID] {
			need := line.Need(item.Qty, menu.BatchYield)
			stock, err := StockOf(ctx, order.BranchID, line.IngredientID)
			if err != nil {
				return err
			}
			value := takeValue(stock, need)
			orderID := order.ID
			if _, err := applyMove(ctx, move{BranchID: order.BranchID, IngredientID: line.IngredientID, Date: in.Date, Kind: "production", Qty: -need, Value: -value, Note: order.Number, RefID: &orderID, UserID: in.UserID}); err != nil {
				return err
			}
			cost += value
		}
		material += cost
		wage := menu.LabourCost * item.Qty
		labour += wage
		if _, err := db.Exec(ctx, "UPDATE order_items SET cost = ? WHERE id = ?", cost+wage, item.ID); err != nil {
			return err
		}
	}
	_, err = Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "Masak " + order.Number, SourceType: "order", SourceID: order.ID, Event: "produced", UserID: in.UserID,
		Lines: []Line{Debit(KeyWIP, material+labour), Credit(models.KeyInventory, material), Credit(models.KeyWagesPayable, labour)}})
	return err
}

func finish(ctx context.Context, order Order, in MoveInput) error {
	cost, err := orderCost(ctx, order.ID)
	if err != nil {
		return err
	}
	_, err = Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "Siap " + order.Number, SourceType: "order", SourceID: order.ID, Event: "ready", UserID: in.UserID,
		Lines: []Line{Debit(KeyFinished, cost), Credit(KeyWIP, cost)}})
	return err
}

func deliver(ctx context.Context, order Order, in MoveInput) error {
	cost, err := orderCost(ctx, order.ID)
	if err != nil {
		return err
	}
	if _, err := Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "Penjualan " + order.Number, SourceType: "order", SourceID: order.ID, Event: "delivered", UserID: in.UserID,
		Lines: []Line{
			Debit(models.KeyCustomerDeposit, order.Paid),
			Debit(models.KeyReceivable, order.Total-order.Paid),
			Debit(models.KeyDiscount, order.Discount),
			Credit(models.KeySales, order.Subtotal),
			Credit(KeyDelivery, order.DeliveryFee),
		}}); err != nil {
		return err
	}
	_, err = Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "Modal masakan " + order.Number, SourceType: "order", SourceID: order.ID, Event: "cogs", UserID: in.UserID,
		Lines: []Line{Debit(models.KeyCOGS, cost), Credit(KeyFinished, cost)}})
	return err
}

func cancel(ctx context.Context, order Order, in MoveInput) error {
	if strings.TrimSpace(in.Reason) == "" {
		return Problem("reason", "Tulis alasan pembatalan.")
	}
	if order.Status == StatusCooking || order.Status == StatusReady {
		cost, err := orderCost(ctx, order.ID)
		if err != nil {
			return err
		}
		from := KeyWIP
		if order.Status == StatusReady {
			from = KeyFinished
		}
		if _, err := Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "Rugi batal " + order.Number, SourceType: "order", SourceID: order.ID, Event: "cancelled", UserID: in.UserID,
			Lines: []Line{Debit(models.KeyStockLoss, cost), Credit(from, cost)}}); err != nil {
			return err
		}
	}
	if order.Paid == 0 {
		return nil
	}
	var credit Line
	switch in.Deposit {
	case "refund":
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return err
		}
		credit = CreditAccount(in.CashAccountID, order.Paid)
	case "keep":
		credit = Credit(KeyForfeit, order.Paid)
	default:
		return Problem("deposit", "Pilih uang muka dikembalikan atau hangus.")
	}
	_, err := Post(ctx, Entry{BranchID: order.BranchID, Date: in.Date, Description: "DP batal " + order.Number, SourceType: "order", SourceID: order.ID, Event: "deposit_closed", UserID: in.UserID,
		Lines: []Line{Debit(models.KeyCustomerDeposit, order.Paid), credit}})
	return err
}

// ProduceDate cooks every confirmed order due on a date, all or nothing.
func ProduceDate(ctx context.Context, branchID int64, date string, userID *int64) (int, error) {
	if !ValidDate(date) {
		return 0, Problem("date", "Tanggal tidak valid.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		type row struct {
			ID int64 `db:"id"`
		}
		rows, err := db.Select[row](ctx, "SELECT id FROM orders WHERE branch_id = ? AND due_date = ? AND status = ? ORDER BY due_time", branchID, date, StatusConfirmed)
		if err != nil {
			return 0, err
		}
		if len(rows) == 0 {
			return 0, Problem("date", "Tidak ada pesanan yang menunggu dimasak di tanggal itu.")
		}
		for _, r := range rows {
			if err := MoveOrder(ctx, r.ID, MoveInput{To: StatusCooking, UserID: userID}); err != nil {
				return 0, err
			}
		}
		return len(rows), nil
	})
}
