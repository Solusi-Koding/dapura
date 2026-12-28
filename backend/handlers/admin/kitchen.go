package admin

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "golang.org/x/image/webp"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"dapura/models"
	"dapura/services"
)

type menuRow struct {
	services.MenuItem
	services.Costing
	Recipe     []services.RecipeLine `json:"recipe"`
	Capacities map[int64]int64       `json:"capacities"`
	Left       *int64                `json:"left,omitempty"`
}

func ListMenu(r *web.Request) *web.Response {
	date := r.URL.Query().Get("date")
	if date != "" && !services.ValidDate(date) {
		return web.Invalid("date", "Tanggal tidak valid.")
	}
	branch := ReadBranch(r)
	exceptOrder, _ := strconv.ParseInt(r.URL.Query().Get("except_order_id"), 10, 64)
	items, err := db.Select[services.MenuItem](r, "SELECT * FROM menu_items ORDER BY is_active DESC, category, name")
	if err != nil {
		return web.Fail(err)
	}
	recipes, err := services.Recipes(r)
	if err != nil {
		return web.Fail(err)
	}
	ingredients, err := services.Ingredients(r)
	if err != nil {
		return web.Fail(err)
	}
	stock, err := services.StockByIngredient(r, max(branch, 0))
	if err != nil {
		return web.Fail(err)
	}
	type capRow struct {
		MenuID   int64 `db:"menu_id"`
		BranchID int64 `db:"branch_id"`
		Capacity int64 `db:"capacity"`
	}
	caps, err := db.Select[capRow](r, "SELECT menu_id, branch_id, capacity FROM menu_capacities")
	if err != nil {
		return web.Fail(err)
	}
	var booked map[int64]int64
	if date != "" && branch > 0 {
		booked, err = services.Booked(r, branch, date, max(exceptOrder, 0))
		if err != nil {
			return web.Fail(err)
		}
	}
	out := make([]menuRow, 0, len(items))
	for _, item := range items {
		row := menuRow{MenuItem: item, Recipe: append([]services.RecipeLine{}, recipes[item.ID]...), Capacities: map[int64]int64{}}
		row.Costing = services.CostOf(item, recipes[item.ID], ingredients, stock)
		for _, c := range caps {
			if c.MenuID == item.ID {
				row.Capacities[c.BranchID] = c.Capacity
			}
		}
		if date != "" && branch > 0 {
			if limit := row.Capacities[branch]; limit > 0 {
				left := max(limit-booked[item.ID], 0)
				row.Left = &left
			}
		}
		out = append(out, row)
	}
	return web.JSON(map[string]any{"menu": out})
}

type menuForm struct {
	services.MenuItem
	Recipe     []services.RecipeLine `json:"recipe"`
	Capacities map[int64]int64       `json:"capacities"`
}

func SaveMenu(r *web.Request) *web.Response {
	var form menuForm
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	var id int64
	if r.PathValue("id") != "" {
		var err error
		if id, err = r.PathInt("id"); err != nil {
			return web.Abort(http.StatusBadRequest)
		}
	}
	form.Name = strings.TrimSpace(form.Name)
	switch {
	case form.Name == "" || len(form.Name) > 100:
		return web.Invalid("name", "Isi nama menu.")
	case form.Price <= 0 || form.Price > 1_000_000_000:
		return web.Invalid("price", "Harga jual harus lebih dari 0.")
	case form.MinOrder < 1 || form.BatchYield < 1:
		return web.Invalid("min_order", "Minimal pesan dan hasil resep minimal 1.")
	case form.LeadDays < 0 || form.LeadDays > 60 || form.LabourCost < 0 || form.TargetMargin < 0 || form.TargetMargin > 95:
		return web.Invalid("target_margin", "Cek lagi hari persiapan, upah, dan target untung (0 sampai 95).")
	case len(form.Description) > 500 || len(form.Category) > 60 || len(form.StorageNote) > 120 || len(form.Recipe) > 60:
		return web.Invalid("description", "Tulisan atau resep terlalu panjang.")
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		values := db.Values{
			"name": form.Name, "category": strings.TrimSpace(form.Category), "description": strings.TrimSpace(form.Description),
			"storage_note": strings.TrimSpace(form.StorageNote), "price": form.Price, "min_order": form.MinOrder, "lead_days": form.LeadDays,
			"batch_yield": form.BatchYield, "labour_cost": form.LabourCost, "target_margin": form.TargetMargin, "is_active": form.IsActive,
		}
		if id == 0 {
			created, err := db.Table("menu_items").InsertGetID(ctx, values)
			if err != nil {
				return err
			}
			id = created
		} else {
			if _, err := db.Table("menu_items").Find[services.MenuItem](ctx, id); err != nil {
				return err
			}
			if _, err := db.Table("menu_items").Where("id", "=", id).Update(ctx, values); err != nil {
				return err
			}
		}
		for _, table := range []string{"recipe_lines", "menu_capacities"} {
			if _, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE menu_id = ?", id); err != nil {
				return err
			}
		}
		for _, line := range form.Recipe {
			if line.Qty <= 0 {
				return services.Problem("recipe", "Jumlah bahan di resep harus lebih dari 0.")
			}
			if _, err := services.IngredientByID(ctx, line.IngredientID); err != nil {
				return err
			}
			if err := db.Table("recipe_lines").Insert(ctx, db.Values{"menu_id": id, "ingredient_id": line.IngredientID, "qty": line.Qty, "per_portion": line.PerPortion}); err != nil {
				return err
			}
		}
		for branchID, capacity := range form.Capacities {
			if err := db.Table("menu_capacities").Insert(ctx, db.Values{"menu_id": id, "branch_id": branchID, "capacity": max(capacity, 0)}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Fail(err)
	}
	return web.JSON(map[string]any{"id": id})
}

const maxPhoto = 5 << 20

// UploadDir holds menu photos. Files are always re-encoded as JPEG, so nothing uploaded is served as it arrived.
var UploadDir = filepath.Join("storage", "uploads", "menu")

type photoForm struct {
	Photo *web.Upload `json:"photo"`
}

func UploadPhoto(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if _, err := db.Table("menu_items").Find[services.MenuItem](r, id); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[photoForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Photo == nil {
		return web.Invalid("photo", "Pilih file foto.")
	}
	if form.Photo.Size > maxPhoto {
		return web.Invalid("photo", "Ukuran foto maksimal 5 MB.")
	}
	file, err := form.Photo.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPhoto+1))
	if err != nil {
		return web.Fail(err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width*config.Height > 40_000_000 {
		return web.Invalid("photo", "File harus foto JPG, PNG, atau WebP.")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return web.Invalid("photo", "File foto rusak.")
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, shrink(img, 1200), &jpeg.Options{Quality: 82}); err != nil {
		return web.Fail(err)
	}
	name := make([]byte, 16)
	_, _ = rand.Read(name)
	filename := hex.EncodeToString(name) + ".jpg"
	if err := os.MkdirAll(UploadDir, 0o755); err != nil {
		return web.Fail(err)
	}
	if err := os.WriteFile(filepath.Join(UploadDir, filename), out.Bytes(), 0o644); err != nil {
		return web.Fail(err)
	}
	url := "/api/public/media/" + filename
	if _, err := db.Table("menu_items").Where("id", "=", id).Update(r, db.Values{"photo": url}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"photo": url})
}

// shrink scales down with nearest neighbour sampling over a flattened white background.
func shrink(src image.Image, limit int) image.Image {
	b := src.Bounds()
	flat := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(flat, flat.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, b.Min, draw.Over)
	long := max(b.Dx(), b.Dy())
	if long <= limit {
		return flat
	}
	w, h := max(b.Dx()*limit/long, 1), max(b.Dy()*limit/long, 1)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := y*b.Dy()/h, max((y+1)*b.Dy()/h, y*b.Dy()/h+1)
		for x := range w {
			x0, x1 := x*b.Dx()/w, max((x+1)*b.Dx()/w, x*b.Dx()/w+1)
			var sum [4]int
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					i := flat.PixOffset(sx, sy)
					for c := range 4 {
						sum[c] += int(flat.Pix[i+c])
					}
				}
			}
			n, o := (y1-y0)*(x1-x0), dst.PixOffset(x, y)
			for c := range 4 {
				dst.Pix[o+c] = uint8(sum[c] / n)
			}
		}
	}
	return dst
}

type ingredientRow struct {
	services.Ingredient
	Stock  int64  `json:"stock"`
	Value  int64  `json:"value"`
	Low    bool   `json:"low"`
	Expiry string `json:"expiry"`
}

func ListIngredients(r *web.Request) *web.Response {
	branch := ReadBranch(r)
	rows, err := db.Select[services.Ingredient](r, "SELECT * FROM ingredients ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	stock, err := services.StockByIngredient(r, branch)
	if err != nil {
		return web.Fail(err)
	}
	type stockBranchRow struct {
		BranchID     int64 `db:"branch_id"`
		IngredientID int64 `db:"ingredient_id"`
		Qty          int64 `db:"qty"`
	}
	branchStocks, err := db.Select[stockBranchRow](r,
		"SELECT branch_id, ingredient_id, qty FROM stocks WHERE qty > 0 AND (? = 0 OR branch_id = ?)",
		branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	remaining := map[[2]int64]int64{}
	for _, s := range branchStocks {
		remaining[[2]int64{s.BranchID, s.IngredientID}] = s.Qty
	}
	type batchRow struct {
		BranchID     int64  `db:"branch_id"`
		IngredientID int64  `db:"ingredient_id"`
		Qty          int64  `db:"qty"`
		Expiry       string `db:"expiry_date"`
	}
	// Walk newest purchases back until current stock is covered, then take the earliest expiry
	// among those active batches so a soon-to-expire batch is never masked by a newer delivery.
	batches, err := db.Select[batchRow](r, `
		SELECT p.branch_id, pi.ingredient_id, pi.qty, pi.expiry_date
		FROM purchase_items pi JOIN purchases p ON p.id = pi.purchase_id
		WHERE (? = 0 OR p.branch_id = ?)
		ORDER BY p.purchase_date DESC, p.id DESC, pi.id DESC`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	expiry := map[int64]string{}
	for _, b := range batches {
		key := [2]int64{b.BranchID, b.IngredientID}
		rem := remaining[key]
		if rem <= 0 {
			continue
		}
		if b.Expiry != "" {
			if cur := expiry[b.IngredientID]; cur == "" || b.Expiry < cur {
				expiry[b.IngredientID] = b.Expiry
			}
		}
		remaining[key] = rem - b.Qty
	}
	out := make([]ingredientRow, 0, len(rows))
	for _, in := range rows {
		s := stock[in.ID]
		row := ingredientRow{Ingredient: in, Stock: s.Qty, Value: s.Value, Low: in.IsActive && s.Qty <= in.MinStock}
		if s.Qty > 0 {
			row.Expiry = expiry[in.ID]
		}
		out = append(out, row)
	}
	return web.JSON(map[string]any{"ingredients": out})
}

func SaveIngredient(r *web.Request) *web.Response {
	var form services.Ingredient
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	form.Name, form.Unit, form.PurchaseUnit = strings.TrimSpace(form.Name), strings.TrimSpace(form.Unit), strings.TrimSpace(form.PurchaseUnit)
	if form.Name == "" || len(form.Name) > 80 || form.Unit == "" || len(form.Unit) > 12 || form.PurchaseUnit == "" || len(form.PurchaseUnit) > 20 {
		return web.Invalid("name", "Isi nama, satuan resep, dan satuan beli.")
	}
	if form.PackSize < 1 || form.PackSize > 1_000_000 || form.MinStock < 0 || form.LastPrice < 0 {
		return web.Invalid("pack_size", "Isi satuan beli minimal 1, dan angka lain tidak boleh minus.")
	}
	values := db.Values{"name": form.Name, "min_stock": form.MinStock, "is_active": form.IsActive}
	var err error
	if r.PathValue("id") == "" {
		values["unit"], values["purchase_unit"], values["pack_size"] = form.Unit, form.PurchaseUnit, form.PackSize
		values["last_price"] = form.LastPrice
		_, err = db.Table("ingredients").InsertGetID(r, values)
	} else {
		id, idErr := r.PathInt("id")
		if idErr != nil {
			return web.Abort(http.StatusBadRequest)
		}
		// Units are fixed once created: stock and recipes are stored in them.
		values["purchase_unit"] = form.PurchaseUnit
		_, err = db.Table("ingredients").Where("id", "=", id).Update(r, values)
	}
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "Bahan dengan nama ini sudah ada.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

type moveRow struct {
	ID         int64  `db:"id" json:"id"`
	Date       string `db:"move_date" json:"date"`
	Kind       string `db:"kind" json:"kind"`
	Qty        int64  `db:"qty" json:"qty"`
	Note       string `db:"note" json:"note"`
	BranchName string `db:"branch_name" json:"branch_name"`
}

func ListMoves(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	branch := ReadBranch(r)
	rows, err := db.Select[moveRow](r, `
		SELECT m.id, m.move_date, m.kind, m.qty, m.note, b.name AS branch_name FROM stock_moves m JOIN branches b ON b.id = m.branch_id
		WHERE m.ingredient_id = ? AND (? = 0 OR m.branch_id = ?) ORDER BY m.id DESC LIMIT 40`, id, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"moves": rows})
}

type stockForm struct {
	BranchID   int64  `json:"branch_id"`
	ToBranchID int64  `json:"to_branch_id"`
	Qty        int64  `json:"qty"`
	Note       string `json:"note"`
	RequestKey string `json:"request_key"`
}

func StockAction(r *web.Request) *web.Response {
	action := r.PathValue("action")
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if action != "waste" && models.CurrentUser(r).Role == models.RoleStaff {
		return Forbidden()
	}
	var form stockForm
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	if form.RequestKey == "" || len(form.RequestKey) > 64 || len(form.Note) > 200 {
		return web.Invalid("note", "Permintaan tidak lengkap. Muat ulang halaman.")
	}
	change := services.StockChange{BranchID: branch, IngredientID: id, Qty: form.Qty, Note: strings.TrimSpace(form.Note), Date: services.Today(), UserID: UserID(r), RequestKey: form.RequestKey}
	switch action {
	case "waste":
		err = services.Waste(r, change)
	case "adjust":
		err = services.Adjust(r, change)
	case "transfer":
		if err := activeBranch(r, form.ToBranchID); err != nil {
			return Fail(err)
		}
		err = services.Transfer(r, change, form.ToBranchID)
	default:
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func activeBranch(ctx context.Context, id int64) error {
	n, err := db.Table("branches").Where("id", "=", id).Where("is_active", "=", true).Count(ctx)
	if err == nil && n == 0 {
		return services.Problem("to_branch_id", "Cabang tujuan tidak ditemukan.")
	}
	return err
}

type purchaseRow struct {
	ID         int64  `db:"id" json:"id"`
	BranchID   int64  `db:"branch_id" json:"branch_id"`
	Number     string `db:"number" json:"number"`
	Date       string `db:"purchase_date" json:"date"`
	Supplier   string `db:"supplier" json:"supplier"`
	Total      int64  `db:"total" json:"total"`
	Paid       int64  `db:"paid" json:"paid"`
	BranchName string `db:"branch_name" json:"branch_name"`
	Items      string `db:"items" json:"items"`
}

func ListPurchases(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 20)
	total, err := db.Table("purchases").WhereRaw("(? = 0 OR branch_id = ?)", branch, branch).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[purchaseRow](r, `
		SELECT p.id, p.branch_id, p.number, p.purchase_date, p.supplier, p.total, p.paid, b.name AS branch_name,
			(SELECT GROUP_CONCAT(i.name, ', ') FROM purchase_items pi JOIN ingredients i ON i.id = pi.ingredient_id WHERE pi.purchase_id = p.id) AS items
		FROM purchases p JOIN branches b ON b.id = p.branch_id
		WHERE (? = 0 OR p.branch_id = ?) ORDER BY (p.paid < p.total) DESC, p.id DESC LIMIT ? OFFSET ?`, branch, branch, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"purchases": rows, "meta": BuildMeta(page, int64(total))})
}

func CreatePurchase(r *web.Request) *web.Response {
	var form services.PurchaseInput
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	if form.RequestKey == "" || len(form.RequestKey) > 64 || len(form.Supplier) > 100 {
		return web.Invalid("supplier", "Permintaan tidak lengkap. Muat ulang halaman.")
	}
	form.BranchID, form.UserID = branch, UserID(r)
	if form.Date == "" {
		form.Date = services.Today()
	}
	id, err := services.RecordPurchase(r, form)
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

type payForm struct {
	BranchID      int64  `json:"branch_id"`
	CashAccountID int64  `json:"cash_account_id"`
	Amount        int64  `json:"amount"`
	RequestKey    string `json:"request_key"`
}

func PayPurchase(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	row, err := db.Table("purchases").Find[struct {
		BranchID int64 `db:"branch_id"`
	}](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, row.BranchID) {
		return Forbidden()
	}
	var form payForm
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	if len(form.RequestKey) > 64 {
		return web.Invalid("request_key", "Permintaan tidak valid.")
	}
	if err := services.PayPurchase(r, id, form.CashAccountID, form.Amount, services.Today(), form.RequestKey, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func Wages(r *web.Request) *web.Response {
	owed, err := services.WagesOwed(r, ReadBranch(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"owed": owed})
}

func PayWages(r *web.Request) *web.Response {
	var form payForm
	if err := decodeJSON(r, &form); err != nil {
		return Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	if form.RequestKey == "" || len(form.RequestKey) > 64 {
		return web.Invalid("amount", "Permintaan tidak lengkap. Muat ulang halaman.")
	}
	if err := services.PayWages(r, branch, form.CashAccountID, form.Amount, services.Today(), form.RequestKey, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}
