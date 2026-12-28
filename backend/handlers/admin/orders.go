package admin

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"dapura/models"
	"dapura/services"
)

type orderRow struct {
	services.Order
	BranchName string               `db:"branch_name" json:"branch_name"`
	Items      []services.OrderItem `db:"-" json:"items"`
}

const orderSelect = "SELECT o.*, b.name AS branch_name FROM orders o JOIN branches b ON b.id = o.branch_id "

func withItems(r *web.Request, rows []orderRow) error {
	for i := range rows {
		items, err := services.ItemsOf(r, rows[i].ID)
		if err != nil {
			return err
		}
		rows[i].Items = items
	}
	return nil
}

func ListOrders(r *web.Request) *web.Response {
	q, branch, page := r.URL.Query(), ReadBranch(r), ParsePage(r, 20)
	where := "WHERE (? = 0 OR o.branch_id = ?)"
	args := []any{branch, branch}
	if status := q.Get("status"); status != "" {
		where += " AND o.status = ?"
		args = append(args, status)
	}
	if q.Get("unpaid") != "" {
		where += " AND o.paid < o.total AND o.status != 'dibatalkan'"
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		like := "%" + search + "%"
		where += " AND (o.customer_name LIKE ? OR o.phone LIKE ? OR o.number LIKE ?)"
		phone := like
		if normal := services.Phone(search); len(normal) >= 5 {
			phone = "%" + normal + "%"
		}
		args = append(args, like, phone, like)
	}
	count, err := db.SelectOne[struct {
		N int64 `db:"n"`
	}](r, "SELECT COUNT(*) AS n FROM orders o "+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[orderRow](r, orderSelect+where+" ORDER BY o.due_date DESC, o.due_time, o.id DESC LIMIT ? OFFSET ?", append(args, page.PerPage, page.Offset)...)
	if err != nil {
		return web.Fail(err)
	}
	if err := withItems(r, rows); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"orders": rows, "meta": BuildMeta(page, count.N)})
}

// loadOrder returns the order in the path if this user's branch may see it.
func loadOrder(r *web.Request) (services.Order, *web.Response) {
	id, err := r.PathInt("id")
	if err != nil {
		return services.Order{}, web.Abort(http.StatusBadRequest)
	}
	order, err := db.Table("orders").Find[services.Order](r, id)
	if err != nil {
		return order, web.Fail(err)
	}
	if !CanAccess(r, order.BranchID) {
		return order, Forbidden()
	}
	return order, nil
}

type depositOutcome struct {
	Kind        string `json:"kind"`
	Amount      int64  `json:"amount"`
	Date        string `json:"date"`
	AccountName string `json:"account_name"`
}

func ShowOrder(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	items, err := services.ItemsOf(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := services.PaymentsOf(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	branch, err := db.SelectOne[struct {
		Name string `db:"name"`
	}](r, "SELECT name FROM branches WHERE id = ?", order.BranchID)
	if err != nil {
		return web.Fail(err)
	}
	var outcome *depositOutcome
	if order.Status == services.StatusCancelled {
		rows, err := db.Select[struct {
			Date        string `db:"entry_date"`
			Amount      int64  `db:"amount"`
			AccountName string `db:"account_name"`
			SystemKey   string `db:"system_key"`
		}](r, `
			SELECT e.entry_date, l.credit AS amount, a.name AS account_name, COALESCE(a.system_key, '') AS system_key
			FROM journal_entries e
			JOIN journal_lines l ON l.entry_id = e.id
			JOIN accounts a ON a.id = l.account_id
			WHERE e.source_type = 'order' AND e.source_id = ? AND e.source_event = 'deposit_closed' AND l.credit > 0
			ORDER BY e.id DESC LIMIT 1`, order.ID)
		if err != nil {
			return web.Fail(err)
		}
		if len(rows) > 0 {
			kind := "refund"
			if rows[0].SystemKey == services.KeyForfeit {
				kind = "keep"
			}
			outcome = &depositOutcome{Kind: kind, Amount: rows[0].Amount, Date: rows[0].Date, AccountName: rows[0].AccountName}
		}
	}
	return web.JSON(map[string]any{"order": orderRow{Order: order, BranchName: branch.Name, Items: items}, "items": items, "payments": payments, "deposit_outcome": outcome})
}

func orderInput(r *web.Request) (services.OrderInput, error) {
	var in services.OrderInput
	if err := decodeJSON(r, &in); err != nil {
		return in, err
	}
	if len(in.RequestKey) > 64 {
		return in, services.Problem("request_key", "Permintaan tidak valid.")
	}
	in.Source, in.UserID, in.Today = "staff", UserID(r), services.Today()
	in.CanOverride = models.CurrentUser(r).IsOwner()
	return in, nil
}

func CreateOrder(r *web.Request) *web.Response {
	in, err := orderInput(r)
	if err != nil {
		return Fail(err)
	}
	if in.RequestKey == "" {
		return web.Invalid("request_key", "Permintaan tidak lengkap. Muat ulang halaman.")
	}
	if in.BranchID, err = WriteBranch(r, in.BranchID); err != nil {
		return Fail(err)
	}
	order, err := services.CreateOrder(r, in)
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": order.ID, "number": order.Number})
}

func UpdateOrder(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	in, err := orderInput(r)
	if err != nil {
		return Fail(err)
	}
	if err := services.UpdateOrder(r, order.ID, in); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func MoveOrder(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	var in services.MoveInput
	if err := decodeJSON(r, &in); err != nil {
		return Fail(err)
	}
	if len(in.Reason) > 200 {
		return web.Invalid("reason", "Alasan terlalu panjang.")
	}
	if in.To == "dibatalkan" && order.Paid > 0 && models.CurrentUser(r).Role == models.RoleStaff {
		return web.JSON(map[string]any{"message": "Pesanan ini sudah dibayar. Minta pemilik atau admin cabang untuk membatalkannya."}).WithStatus(http.StatusForbidden)
	}
	in.UserID = UserID(r)
	if err := services.MoveOrder(r, order.ID, in); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func CreatePayment(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	var form payForm
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	if form.RequestKey == "" || len(form.RequestKey) > 64 {
		return web.Invalid("amount", "Permintaan tidak lengkap. Muat ulang halaman.")
	}
	if err := services.RecordPayment(r, services.PaymentInput{OrderID: order.ID, CashAccountID: form.CashAccountID, Amount: form.Amount, Date: services.Today(), RequestKey: form.RequestKey, UserID: UserID(r)}); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func VoidPayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	payment, err := db.SelectOne[services.Payment](r, "SELECT id, order_id, branch_id, pay_date, cash_account_id, amount, voided_at FROM payments WHERE id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, payment.BranchID) {
		return Forbidden()
	}
	if err := services.VoidPayment(r, payment, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func Produce(r *web.Request) *web.Response {
	var form struct {
		BranchID int64  `json:"branch_id"`
		Date     string `json:"date"`
	}
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	n, err := services.ProduceDate(r, branch, form.Date, UserID(r))
	if err != nil {
		return Fail(err)
	}
	return web.JSON(map[string]any{"produced": n})
}

type daySummary struct {
	Date     string `db:"due_date" json:"date"`
	Orders   int64  `db:"orders" json:"orders"`
	Portions int64  `db:"portions" json:"portions"`
}

type dayTotal struct {
	Date string `db:"due_date" json:"date"`
	Name string `db:"name" json:"name"`
	Qty  int64  `db:"qty" json:"qty"`
}

// Day is the start screen: a seven-day strip plus everything about one chosen date.
func Day(r *web.Request) *web.Response {
	branch, today := ReadBranch(r), services.Today()
	date, start := r.URL.Query().Get("date"), r.URL.Query().Get("start")
	if !services.ValidDate(date) {
		date = today
	}
	if !services.ValidDate(start) {
		start = today
	}
	week, err := db.Select[daySummary](r, `
		SELECT o.due_date, COUNT(DISTINCT o.id) AS orders, COALESCE(SUM(i.qty), 0) AS portions
		FROM orders o JOIN order_items i ON i.order_id = o.id
		WHERE (? = 0 OR o.branch_id = ?) AND o.due_date >= ? AND o.due_date <= ? AND o.status != 'dibatalkan'
		GROUP BY o.due_date`, branch, branch, start, services.AddDays(start, 6))
	if err != nil {
		return web.Fail(err)
	}
	totals, err := db.Select[dayTotal](r, `
		SELECT o.due_date, i.name, SUM(i.qty) AS qty FROM orders o JOIN order_items i ON i.order_id = o.id
		WHERE (? = 0 OR o.branch_id = ?) AND o.due_date >= ? AND o.due_date <= ? AND o.status NOT IN ('dibatalkan', 'baru')
		GROUP BY o.due_date, i.name ORDER BY o.due_date, qty DESC`, branch, branch, start, services.AddDays(start, 6))
	if err != nil {
		return web.Fail(err)
	}
	orders, err := db.Select[orderRow](r, orderSelect+"WHERE (? = 0 OR o.branch_id = ?) AND o.due_date = ? AND o.status != 'dibatalkan' ORDER BY o.due_time, o.id", branch, branch, date)
	if err != nil {
		return web.Fail(err)
	}
	unpaid, err := db.Select[orderRow](r, orderSelect+`WHERE (? = 0 OR o.branch_id = ?) AND o.paid < o.total AND o.status NOT IN ('dibatalkan', 'baru') AND o.due_date <= ?
		ORDER BY o.due_date, o.id LIMIT 30`, branch, branch, services.AddDays(today, 1))
	if err != nil {
		return web.Fail(err)
	}
	fresh, err := db.Select[orderRow](r, orderSelect+"WHERE (? = 0 OR o.branch_id = ?) AND o.status = 'baru' ORDER BY o.due_date, o.due_time LIMIT 20", branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	for _, rows := range [][]orderRow{orders, unpaid, fresh} {
		if err := withItems(r, rows); err != nil {
			return web.Fail(err)
		}
	}
	low, err := db.SelectOne[struct {
		N int64 `db:"n"`
	}](r, `SELECT COUNT(*) AS n FROM ingredients i WHERE i.is_active = 1 AND
		COALESCE((SELECT SUM(qty) FROM stocks s WHERE s.ingredient_id = i.id AND (? = 0 OR s.branch_id = ?)), 0) <= i.min_stock`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"today": today, "date": date, "start": start, "week": week, "totals": totals, "orders": orders, "unpaid": unpaid, "new": fresh, "low_stock": low.N})
}

func Shopping(r *web.Request) *web.Response {
	branch, err := WriteBranch(r, ReadBranch(r))
	if err != nil {
		return Fail(err)
	}
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if !services.ValidDate(from) || !services.ValidDate(to) || from > to {
		return web.Invalid("from", "Rentang tanggal tidak valid.")
	}
	rows, err := services.Shopping(r, branch, from, to)
	if err != nil {
		return Fail(err)
	}
	return web.JSON(map[string]any{"items": rows, "branch_id": branch})
}
