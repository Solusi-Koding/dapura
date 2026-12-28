package services

import (
	"context"
	"fmt"
	"math/bits"
	"strings"

	"go.laravel.com/db"

	"dapura/models"
)

const (
	KeyWIP      = "wip"
	KeyFinished = "finished_goods"
	KeyDelivery = "delivery_income"
	KeyForfeit  = "forfeit_income"
)

const maxQty = 1_000_000_000

type Ingredient struct {
	ID           int64  `db:"id" json:"id"`
	Name         string `db:"name" json:"name"`
	Unit         string `db:"unit" json:"unit"`
	PurchaseUnit string `db:"purchase_unit" json:"purchase_unit"`
	PackSize     int64  `db:"pack_size" json:"pack_size"`
	MinStock     int64  `db:"min_stock" json:"min_stock"`
	LastPrice    int64  `db:"last_price" json:"last_price"`
	PrevPrice    int64  `db:"prev_price" json:"prev_price"`
	IsActive     bool   `db:"is_active" json:"is_active"`
}

type Stock struct {
	Qty   int64 `db:"qty" json:"qty"`
	Value int64 `db:"value" json:"value"`
}

// mulDiv returns a*b/c rounded half up, without overflowing on the way.
func mulDiv(a, b, c int64) int64 {
	if c <= 0 || a <= 0 || b <= 0 {
		return 0
	}
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(c/2), 0)
	q, _ := bits.Div64(hi+carry, lo, uint64(c))
	return int64(q)
}

// FormatQty shows a stored quantity in the purchase unit once it reaches one pack.
func FormatQty(qty int64, in Ingredient) string {
	if in.PackSize > 1 && (qty >= in.PackSize || qty <= -in.PackSize) {
		text := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", float64(qty)/float64(in.PackSize)), "0"), ".")
		return strings.Replace(text, ".", ",", 1) + " " + in.PurchaseUnit
	}
	return fmt.Sprintf("%d %s", qty, in.Unit)
}

func IngredientByID(ctx context.Context, id int64) (Ingredient, error) {
	rows, err := db.Select[Ingredient](ctx, "SELECT * FROM ingredients WHERE id = ?", id)
	if err != nil {
		return Ingredient{}, err
	}
	if len(rows) == 0 {
		return Ingredient{}, Problem("ingredient_id", "Bahan tidak ditemukan.")
	}
	return rows[0], nil
}

func StockOf(ctx context.Context, branchID, ingredientID int64) (Stock, error) {
	rows, err := db.Select[Stock](ctx, "SELECT qty, value FROM stocks WHERE branch_id = ? AND ingredient_id = ?", branchID, ingredientID)
	if err != nil || len(rows) == 0 {
		return Stock{}, err
	}
	return rows[0], nil
}

type move struct {
	BranchID, IngredientID int64
	Date, Kind, Note       string
	Qty, Value             int64
	RefID                  *int64
	UserID                 *int64
	RequestKey             string
}

// applyMove is the only writer of stock. Keeping quantity and total value together
// makes the moving average exact: an emptied item is also worth exactly zero.
func applyMove(ctx context.Context, m move) (int64, error) {
	current, err := StockOf(ctx, m.BranchID, m.IngredientID)
	if err != nil {
		return 0, err
	}
	if current.Qty+m.Qty < 0 {
		in, err := IngredientByID(ctx, m.IngredientID)
		if err != nil {
			return 0, err
		}
		return 0, Problem("qty", "Stok %s tidak cukup: tersedia %s.", in.Name, FormatQty(current.Qty, in))
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO stocks (branch_id, ingredient_id, qty, value) VALUES (?, ?, ?, ?)
		ON CONFLICT (branch_id, ingredient_id) DO UPDATE SET qty = excluded.qty, value = excluded.value`,
		m.BranchID, m.IngredientID, current.Qty+m.Qty, current.Value+m.Value); err != nil {
		return 0, err
	}
	id, err := db.Table("stock_moves").InsertGetID(ctx, db.Values{
		"branch_id": m.BranchID, "ingredient_id": m.IngredientID, "move_date": m.Date, "kind": m.Kind,
		"qty": m.Qty, "value": m.Value, "note": m.Note, "ref_id": m.RefID, "created_by": m.UserID,
		"request_key": nullable(m.RequestKey),
	})
	if db.IsUniqueViolation(err) {
		return 0, errDouble
	}
	return id, err
}

var errDouble = Problem("request_key", "Data ini sudah tersimpan. Muat ulang halaman untuk melihatnya.")

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// takeValue is what qty units cost at the current moving average.
func takeValue(s Stock, qty int64) int64 {
	if qty >= s.Qty {
		return s.Value
	}
	return mulDiv(s.Value, qty, s.Qty)
}

type StockChange struct {
	BranchID, IngredientID int64
	Qty                    int64
	Note                   string
	Date                   string
	UserID                 *int64
	RequestKey             string
}

func (c StockChange) check() error {
	if !ValidDate(c.Date) {
		return Problem("date", "Tanggal tidak valid.")
	}
	if c.Qty < 0 || c.Qty > maxQty {
		return Problem("qty", "Jumlah tidak valid.")
	}
	return nil
}

func Waste(ctx context.Context, c StockChange) error {
	if err := c.check(); err != nil {
		return err
	}
	if c.Qty == 0 {
		return Problem("qty", "Jumlah harus lebih dari 0.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		in, err := IngredientByID(ctx, c.IngredientID)
		if err != nil {
			return err
		}
		stock, err := StockOf(ctx, c.BranchID, c.IngredientID)
		if err != nil {
			return err
		}
		value := takeValue(stock, c.Qty)
		id, err := applyMove(ctx, move{BranchID: c.BranchID, IngredientID: c.IngredientID, Date: c.Date, Kind: "waste", Qty: -c.Qty, Value: -value, Note: c.Note, UserID: c.UserID, RequestKey: c.RequestKey})
		if err != nil {
			return err
		}
		_, err = Post(ctx, Entry{BranchID: c.BranchID, Date: c.Date, Description: "Bahan terbuang: " + in.Name, SourceType: "stock_move", SourceID: id, Event: "waste", UserID: c.UserID,
			Lines: []Line{Debit(models.KeyStockLoss, value), Credit(models.KeyInventory, value)}})
		return err
	})
}

// Adjust sets the stock to the counted quantity.
func Adjust(ctx context.Context, c StockChange) error {
	if err := c.check(); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		in, err := IngredientByID(ctx, c.IngredientID)
		if err != nil {
			return err
		}
		stock, err := StockOf(ctx, c.BranchID, c.IngredientID)
		if err != nil {
			return err
		}
		diff := c.Qty - stock.Qty
		if diff == 0 {
			return Problem("qty", "Jumlahnya sama dengan stok tercatat.")
		}
		var value int64
		switch {
		case diff < 0:
			value = -takeValue(stock, -diff)
		case stock.Qty > 0:
			value = mulDiv(stock.Value, diff, stock.Qty)
		default:
			value = mulDiv(in.LastPrice, diff, in.PackSize)
		}
		id, err := applyMove(ctx, move{BranchID: c.BranchID, IngredientID: c.IngredientID, Date: c.Date, Kind: "adjust", Qty: diff, Value: value, Note: c.Note, UserID: c.UserID, RequestKey: c.RequestKey})
		if err != nil {
			return err
		}
		lines := []Line{Debit(models.KeyInventory, value), Credit(models.KeyStockLoss, value)}
		if value < 0 {
			lines = []Line{Debit(models.KeyStockLoss, -value), Credit(models.KeyInventory, -value)}
		}
		_, err = Post(ctx, Entry{BranchID: c.BranchID, Date: c.Date, Description: "Penyesuaian stok: " + in.Name, SourceType: "stock_move", SourceID: id, Event: "adjust", UserID: c.UserID, Lines: lines})
		return err
	})
}

func Transfer(ctx context.Context, c StockChange, toBranch int64) error {
	if err := c.check(); err != nil {
		return err
	}
	if c.Qty == 0 {
		return Problem("qty", "Jumlah harus lebih dari 0.")
	}
	if c.BranchID == toBranch {
		return Problem("to_branch_id", "Cabang asal dan tujuan harus berbeda.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		in, err := IngredientByID(ctx, c.IngredientID)
		if err != nil {
			return err
		}
		stock, err := StockOf(ctx, c.BranchID, c.IngredientID)
		if err != nil {
			return err
		}
		value := takeValue(stock, c.Qty)
		out, err := applyMove(ctx, move{BranchID: c.BranchID, IngredientID: c.IngredientID, Date: c.Date, Kind: "transfer_out", Qty: -c.Qty, Value: -value, Note: c.Note, UserID: c.UserID, RequestKey: c.RequestKey})
		if err != nil {
			return err
		}
		if _, err := applyMove(ctx, move{BranchID: toBranch, IngredientID: c.IngredientID, Date: c.Date, Kind: "transfer_in", Qty: c.Qty, Value: value, Note: c.Note, RefID: &out, UserID: c.UserID}); err != nil {
			return err
		}
		if value == 0 {
			return nil
		}
		entry := Entry{BranchID: c.BranchID, Date: c.Date, Description: "Kirim bahan antar cabang: " + in.Name, SourceType: "stock_move", SourceID: out, Event: "transfer", UserID: c.UserID}
		target := entry
		target.BranchID = toBranch
		return PostInterBranch(ctx, entry, target, Line{Key: models.KeyInventory}, Line{Key: models.KeyInventory}, value)
	})
}

type PurchaseLine struct {
	IngredientID int64  `json:"ingredient_id"`
	Qty          int64  `json:"qty"`
	Total        int64  `json:"total"`
	ExpiryDate   string `json:"expiry_date"`
}

type PurchaseInput struct {
	BranchID      int64          `json:"branch_id"`
	Date          string         `json:"date"`
	Supplier      string         `json:"supplier"`
	Method        string         `json:"method"`
	CashAccountID int64          `json:"cash_account_id"`
	Items         []PurchaseLine `json:"items"`
	RequestKey    string         `json:"request_key"`
	UserID        *int64         `json:"-"`
}

func RecordPurchase(ctx context.Context, in PurchaseInput) (int64, error) {
	if !ValidDate(in.Date) || in.Date > Today() {
		return 0, Problem("date", "Tanggal belanja tidak valid.")
	}
	if len(in.Items) == 0 || len(in.Items) > 100 {
		return 0, Problem("items", "Isi minimal satu bahan.")
	}
	if in.Method != "cash" && in.Method != "payable" {
		return 0, Problem("method", "Pilih bayar langsung atau utang.")
	}
	var total int64
	for _, line := range in.Items {
		if line.Qty <= 0 || line.Qty > maxQty || line.Total <= 0 || line.Total > 1_000_000_000_000 {
			return 0, Problem("items", "Jumlah dan harga setiap bahan harus lebih dari 0.")
		}
		if line.ExpiryDate != "" && !ValidDate(line.ExpiryDate) {
			return 0, Problem("items", "Tanggal kedaluwarsa tidak valid.")
		}
		total += line.Total
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		number, err := NextNumber(ctx, in.BranchID, "BL", in.Date)
		if err != nil {
			return 0, err
		}
		paid := int64(0)
		if in.Method == "cash" {
			paid = total
		}
		id, err := db.Table("purchases").InsertGetID(ctx, db.Values{
			"branch_id": in.BranchID, "number": number, "purchase_date": in.Date, "supplier": in.Supplier,
			"method": in.Method, "total": total, "paid": paid, "created_by": in.UserID, "request_key": nullable(in.RequestKey),
		})
		if db.IsUniqueViolation(err) {
			return 0, errDouble
		}
		if err != nil {
			return 0, err
		}
		for _, line := range in.Items {
			item, err := IngredientByID(ctx, line.IngredientID)
			if err != nil {
				return 0, err
			}
			if err := db.Table("purchase_items").Insert(ctx, db.Values{"purchase_id": id, "ingredient_id": line.IngredientID, "qty": line.Qty, "total": line.Total, "expiry_date": line.ExpiryDate}); err != nil {
				return 0, err
			}
			if _, err := applyMove(ctx, move{BranchID: in.BranchID, IngredientID: line.IngredientID, Date: in.Date, Kind: "purchase", Qty: line.Qty, Value: line.Total, RefID: &id, UserID: in.UserID}); err != nil {
				return 0, err
			}
			price := mulDiv(line.Total, item.PackSize, line.Qty)
			if _, err := db.Exec(ctx, "UPDATE ingredients SET prev_price = CASE WHEN last_price = ? THEN prev_price ELSE last_price END, last_price = ? WHERE id = ?", price, price, item.ID); err != nil {
				return 0, err
			}
		}
		credit := Credit(models.KeyPayable, total)
		if in.Method == "cash" {
			if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
				return 0, err
			}
			credit = CreditAccount(in.CashAccountID, total)
		}
		_, err = Post(ctx, Entry{BranchID: in.BranchID, Date: in.Date, Description: "Belanja " + number, SourceType: "purchase", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{Debit(models.KeyInventory, total), credit}})
		return id, err
	})
}

func PayPurchase(ctx context.Context, purchaseID, cashAccountID, amount int64, date, requestKey string, userID *int64) error {
	if amount <= 0 {
		return Problem("amount", "Nominal harus lebih dari 0.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		id, err := db.Table("purchase_payments").InsertGetID(ctx, db.Values{
			"purchase_id": purchaseID, "pay_date": date, "cash_account_id": cashAccountID,
			"amount": amount, "created_by": userID, "request_key": nullable(requestKey),
		})
		if db.IsUniqueViolation(err) {
			return errDouble
		}
		if err != nil {
			return err
		}
		res, err := db.Exec(ctx, "UPDATE purchases SET paid = paid + ? WHERE id = ? AND paid + ? <= total", amount, purchaseID, amount)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return Problem("amount", "Pembayaran melebihi sisa utang.")
		}
		type row struct {
			BranchID int64  `db:"branch_id"`
			Number   string `db:"number"`
		}
		purchase, err := db.SelectOne[row](ctx, "SELECT branch_id, number FROM purchases WHERE id = ?", purchaseID)
		if err != nil {
			return err
		}
		if _, err := CashAccount(ctx, cashAccountID); err != nil {
			return err
		}
		_, err = Post(ctx, Entry{BranchID: purchase.BranchID, Date: date, Description: "Bayar utang " + purchase.Number, SourceType: "purchase_payment", SourceID: id, Event: "recorded", UserID: userID,
			Lines: []Line{Debit(models.KeyPayable, amount), CreditAccount(cashAccountID, amount)}})
		return err
	})
}

// WagesOwed is the labour booked into cooking that has not been paid out yet.
func WagesOwed(ctx context.Context, branchID int64) (int64, error) {
	type row struct {
		Total int64 `db:"total"`
	}
	out, err := db.SelectOne[row](ctx, `
		SELECT COALESCE(SUM(l.credit - l.debit), 0) AS total FROM journal_lines l
		JOIN journal_entries e ON e.id = l.entry_id JOIN accounts a ON a.id = l.account_id
		WHERE a.system_key = ? AND (? = 0 OR e.branch_id = ?)`, models.KeyWagesPayable, branchID, branchID)
	return out.Total, err
}

func PayWages(ctx context.Context, branchID, cashAccountID, amount int64, date, requestKey string, userID *int64) error {
	if amount <= 0 {
		return Problem("amount", "Nominal harus lebih dari 0.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		id, err := db.Table("wage_payments").InsertGetID(ctx, db.Values{"branch_id": branchID, "pay_date": date, "cash_account_id": cashAccountID, "amount": amount, "created_by": userID, "request_key": nullable(requestKey)})
		if db.IsUniqueViolation(err) {
			return errDouble
		}
		if err != nil {
			return err
		}
		owed, err := WagesOwed(ctx, branchID)
		if err != nil {
			return err
		}
		if amount > owed {
			return Problem("amount", "Melebihi upah yang belum dibayar.")
		}
		if _, err := CashAccount(ctx, cashAccountID); err != nil {
			return err
		}
		_, err = Post(ctx, Entry{BranchID: branchID, Date: date, Description: "Bayar upah masak", SourceType: "wage_payment", SourceID: id, Event: "recorded", UserID: userID,
			Lines: []Line{Debit(models.KeyWagesPayable, amount), CreditAccount(cashAccountID, amount)}})
		return err
	})
}
