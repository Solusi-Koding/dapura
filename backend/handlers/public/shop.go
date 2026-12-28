package public

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"dapura/handlers/admin"
	"dapura/models"
	"dapura/services"
)

type publicItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Photo       string `json:"photo"`
	Price       int64  `json:"price"`
	MinOrder    int64  `json:"min_order"`
	LeadDays    int    `json:"lead_days"`
	// Left is nil when the kitchen sets no daily limit.
	Left       *int64 `json:"left"`
	Available  bool   `json:"available"`
	Reason     string `json:"reason"`
	ReasonCode string `json:"reason_code"`
}

func pickBranch(r *web.Request, requested int64) (int64, error) {
	branches, err := db.Select[models.Branch](r, "SELECT * FROM branches WHERE is_active = 1 ORDER BY (id = ?) DESC, is_main DESC, id LIMIT 1", requested)
	if err != nil {
		return 0, err
	}
	if len(branches) == 0 || (requested != 0 && branches[0].ID != requested) {
		return 0, services.Problem("branch_id", "Cabang tidak tersedia.")
	}
	return branches[0].ID, nil
}

func Menu(r *web.Request) *web.Response {
	today := services.Today()
	date := r.URL.Query().Get("date")
	if !services.ValidDate(date) || date < today {
		date = today
	}
	requested, _ := strconv.ParseInt(r.URL.Query().Get("branch_id"), 10, 64)
	branch, err := pickBranch(r, requested)
	if err != nil {
		return admin.Fail(err)
	}
	rows, err := db.Select[services.MenuItem](r, "SELECT * FROM menu_items WHERE is_active = 1 ORDER BY id")
	if err != nil {
		return web.Fail(err)
	}
	capacity, err := services.Capacities(r, branch)
	if err != nil {
		return web.Fail(err)
	}
	booked, err := services.Booked(r, branch, date, 0)
	if err != nil {
		return web.Fail(err)
	}
	out := []publicItem{}
	for _, m := range rows {
		item := publicItem{ID: m.ID, Name: m.Name, Category: m.Category, Description: m.Description, Photo: m.Photo, Price: m.Price, MinOrder: m.MinOrder, LeadDays: m.LeadDays, Available: true}
		if limit := capacity[m.ID]; limit > 0 {
			left := max(limit-booked[m.ID], 0)
			item.Left = &left
			if left < m.MinOrder {
				item.Available, item.Reason, item.ReasonCode = false, "Sudah penuh", "full"
			}
		}
		if services.DaysBetween(today, date) < m.LeadDays {
			item.Available, item.Reason, item.ReasonCode = false, "Pesan "+strconv.Itoa(m.LeadDays)+" hari sebelumnya", "lead_time"
		}
		out = append(out, item)
	}
	return web.JSON(map[string]any{"date": date, "today": today, "branch_id": branch, "menu": out})
}

func CreateOrder(r *web.Request) *web.Response {
	var body services.OrderInput
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&body); err != nil {
		return web.Invalid("form", "Data yang dikirim tidak bisa dibaca.")
	}
	if body.RequestKey == "" || len(body.RequestKey) > 64 {
		return web.Invalid("form", "Muat ulang halaman lalu coba lagi.")
	}
	branch, err := pickBranch(r, body.BranchID)
	if err != nil {
		return admin.Fail(err)
	}
	// Only these fields come from the visitor; money and permissions stay with staff.
	order, err := services.CreateOrder(r, services.OrderInput{
		BranchID: branch, CustomerName: body.CustomerName, Phone: body.Phone, Method: body.Method,
		DueDate: body.DueDate, DueTime: body.DueTime, Address: body.Address, Note: body.Note,
		Items: body.Items, RequestKey: body.RequestKey, Source: "public", Today: services.Today(),
	})
	if err != nil {
		return admin.Fail(err)
	}
	return web.Created(map[string]any{"token": order.Token, "number": order.Number, "total": order.Total})
}

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func Track(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if !tokenPattern.MatchString(token) {
		return web.Abort(http.StatusNotFound)
	}
	orders, err := db.Select[services.Order](r, "SELECT * FROM orders WHERE token = ?", token)
	if err != nil {
		return web.Fail(err)
	}
	if len(orders) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	o := orders[0]
	items, err := services.ItemsOf(r, o.ID)
	if err != nil {
		return web.Fail(err)
	}
	company, err := db.SelectOne[models.CompanySetting](r, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return web.Fail(err)
	}
	lines := []map[string]any{}
	for _, item := range items {
		lines = append(lines, map[string]any{"name": item.Name, "qty": item.Qty, "price": item.Price})
	}
	return web.JSON(map[string]any{
		"number": o.Number, "status": o.Status, "method": o.Method, "due_date": o.DueDate, "due_time": o.DueTime,
		"items": lines, "delivery_fee": o.DeliveryFee, "discount": o.Discount, "total": o.Total, "paid": o.Paid,
		"remaining": o.Total - o.Paid,
		"bank": map[string]string{"name": company.BankName, "number": company.BankAccountNumber, "holder": company.BankAccountHolder},
	}).WithHeader("Cache-Control", "no-store")
}

var photoPattern = regexp.MustCompile(`^[0-9a-f]{32}\.jpg$`)

func Media(r *web.Request) *web.Response {
	name := r.PathValue("file")
	if !photoPattern.MatchString(name) {
		return web.Abort(http.StatusNotFound)
	}
	data, err := os.ReadFile(filepath.Join(admin.UploadDir, name))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).WithHeader("Content-Type", "image/jpeg").WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}
