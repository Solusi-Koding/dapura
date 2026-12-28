package services

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/boombuler/barcode/qr"
	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/barcode"
	"go.laravel.com/db"

	"dapura/models"
)

func rupiahPDF(n int64) string {
	s := fmt.Sprintf("%d", max(n, -n))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if n < 0 {
		return "-Rp " + s
	}
	return "Rp " + s
}

var months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
var weekdays = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

func longDate(date string) string {
	t, err := time.Parse(DateLayout, date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%s, %d %s %d", weekdays[t.Weekday()], t.Day(), months[t.Month()-1], t.Year())
}

// plain keeps text inside the core font's Latin-1 range.
func plain(s string) string {
	s = strings.NewReplacer("\u2013", "-", "\u2014", "-", "\u2019", "'", "\u2018", "'", "\u201c", `"`, "\u201d", `"`, "\n", " ").Replace(s)
	var out []byte
	for _, r := range strings.TrimSpace(s) {
		if r >= 32 && r < 256 {
			out = append(out, byte(r))
		}
	}
	return string(out)
}

func pdfBytes(pdf *fpdf.Fpdf) ([]byte, error) {
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	return buf.Bytes(), err
}

func companyAndBranch(ctx context.Context, branchID int64) (models.CompanySetting, models.Branch, error) {
	company, err := db.SelectOne[models.CompanySetting](ctx, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return company, models.Branch{}, err
	}
	branch, err := db.SelectOne[models.Branch](ctx, "SELECT * FROM branches WHERE id = ?", branchID)
	return company, branch, err
}

func ReceiptPDF(ctx context.Context, order Order, trackURL string) ([]byte, error) {
	company, branch, err := companyAndBranch(ctx, order.BranchID)
	if err != nil {
		return nil, err
	}
	items, err := ItemsOf(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	const width, margin = 80.0, 4.0
	inner := width - 2*margin
	draw := func(height float64) (*fpdf.Fpdf, float64) {
		pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: width, Ht: height}})
		pdf.SetMargins(margin, margin, margin)
		pdf.SetAutoPageBreak(false, 0)
		pdf.AddPage()
		center := func(text, style string, size float64) {
			pdf.SetFont("Helvetica", style, size)
			pdf.MultiCell(inner, size*0.45, plain(text), "", "C", false)
		}
		line := func(left, right, style string) {
			pdf.SetFont("Helvetica", style, 9)
			pdf.CellFormat(inner*0.6, 4.6, plain(left), "", 0, "L", false, 0, "")
			pdf.CellFormat(inner*0.4, 4.6, right, "", 1, "R", false, 0, "")
		}
		rule := func() {
			pdf.Ln(1.5)
			pdf.SetDashPattern([]float64{0.8, 0.8}, 0)
			pdf.Line(margin, pdf.GetY(), width-margin, pdf.GetY())
			pdf.SetDashPattern([]float64{}, 0)
			pdf.Ln(1.5)
		}
		center(company.BusinessName, "B", 13)
		center(branch.Name+" "+branch.Address, "", 8)
		if company.Whatsapp != "" {
			center("WA "+company.Whatsapp, "", 8)
		}
		rule()
		line(order.Number, "", "B")
		line("Pemesan: "+order.CustomerName, "", "")
		method := "Diambil"
		if order.Method == "delivery" {
			method = "Diantar"
		}
		pdf.SetFont("Helvetica", "B", 9)
		pdf.MultiCell(inner, 4.4, plain(method+" "+longDate(order.DueDate)+" pukul "+order.DueTime), "", "L", false)
		if order.Address != "" && order.Method == "delivery" {
			pdf.SetFont("Helvetica", "", 8)
			pdf.MultiCell(inner, 3.8, plain(order.Address), "", "L", false)
		}
		rule()
		for _, item := range items {
			pdf.SetFont("Helvetica", "", 9)
			pdf.MultiCell(inner, 4.4, plain(item.Name), "", "L", false)
			line(fmt.Sprintf("  %d x %s", item.Qty, rupiahPDF(item.Price)), rupiahPDF(item.Qty*item.Price), "")
			if item.Note != "" {
				pdf.SetFont("Helvetica", "I", 8)
				pdf.MultiCell(inner, 3.6, "  "+plain(item.Note), "", "L", false)
			}
		}
		rule()
		if order.DeliveryFee > 0 {
			line("Ongkir", rupiahPDF(order.DeliveryFee), "")
		}
		if order.Discount > 0 {
			line("Diskon", "-"+rupiahPDF(order.Discount), "")
		}
		line("Total", rupiahPDF(order.Total), "B")
		line("Sudah dibayar", rupiahPDF(order.Paid), "")
		if order.Total > order.Paid {
			line("Sisa", rupiahPDF(order.Total-order.Paid), "B")
		} else {
			line("Lunas", "", "B")
		}
		rule()
		if company.ReceiptFooter != "" {
			center(company.ReceiptFooter, "", 8)
		}
		pdf.Ln(2)
		key := barcode.RegisterQR(pdf, trackURL, qr.M, qr.Auto)
		y := pdf.GetY()
		barcode.Barcode(pdf, key, (width-26)/2, y, 26, 26, false)
		pdf.SetY(y + 27)
		center("Pindai untuk cek status pesanan", "", 7)
		return pdf, pdf.GetY() + margin
	}
	_, height := draw(1000)
	pdf, _ := draw(height)
	return pdfBytes(pdf)
}

// LabelsPDF prints one 80x50 mm label per order line.
func LabelsPDF(ctx context.Context, order Order) ([]byte, error) {
	company, _, err := companyAndBranch(ctx, order.BranchID)
	if err != nil {
		return nil, err
	}
	items, err := ItemsOf(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: 80, Ht: 50}})
	pdf.SetMargins(5, 4, 5)
	pdf.SetAutoPageBreak(false, 0)
	for _, item := range items {
		menu, err := db.SelectOne[MenuItem](ctx, "SELECT * FROM menu_items WHERE id = ?", item.MenuID)
		if err != nil {
			return nil, err
		}
		pdf.AddPage()
		text := func(value, style string, size, height float64) {
			pdf.SetFont("Helvetica", style, size)
			pdf.SetX(5)
			pdf.CellFormat(70, height, fit(pdf, plain(value), 70), "", 1, "L", false, 0, "")
		}
		text(company.BusinessName, "", 8, 4)
		text(order.CustomerName, "B", 17, 8)
		text(fmt.Sprintf("%d x %s", item.Qty, item.Name), "B", 11, 6)
		text(item.Note, "I", 9, 5)
		text(longDate(order.DueDate)+", "+order.DueTime, "", 9, 5)
		pdf.Line(5, 34, 75, 34)
		pdf.SetXY(5, 36)
		pdf.SetFont("Helvetica", "", 8)
		pdf.MultiCell(70, 3.8, plain(menu.StorageNote), "", "L", false)
	}
	return pdfBytes(pdf)
}

func fit(pdf *fpdf.Fpdf, s string, width float64) string {
	if pdf.GetStringWidth(s) <= width {
		return s
	}
	for len(s) > 0 && pdf.GetStringWidth(s+"...") > width {
		s = s[:len(s)-1]
	}
	return s + "..."
}

func ProductionPDF(ctx context.Context, branchID int64, date string) ([]byte, error) {
	company, branch, err := companyAndBranch(ctx, branchID)
	if err != nil {
		return nil, err
	}
	orders, err := db.Select[Order](ctx, "SELECT * FROM orders WHERE branch_id = ? AND due_date = ? AND status NOT IN ('dibatalkan', 'baru') ORDER BY due_time, id", branchID, date)
	if err != nil {
		return nil, err
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 14)
	pdf.AddPage()
	heading := func(text string, size float64) {
		pdf.SetFont("Helvetica", "B", size)
		pdf.CellFormat(182, size*0.55, plain(text), "", 1, "L", false, 0, "")
	}
	heading("Lembar masak", 20)
	pdf.SetFont("Helvetica", "", 11)
	pdf.CellFormat(182, 6, plain(longDate(date)+"  -  "+company.BusinessName+", "+branch.Name), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	totals := map[string]int64{}
	var names []string
	details := make([][]OrderItem, len(orders))
	for i, order := range orders {
		items, err := ItemsOf(ctx, order.ID)
		if err != nil {
			return nil, err
		}
		details[i] = items
		for _, item := range items {
			if _, ok := totals[item.Name]; !ok {
				names = append(names, item.Name)
			}
			totals[item.Name] += item.Qty
		}
	}
	heading("Yang dimasak", 13)
	pdf.Ln(1)
	pdf.SetDrawColor(180, 180, 180)
	for _, name := range names {
		pdf.SetFont("Helvetica", "B", 14)
		pdf.CellFormat(10, 9, "[  ]", "B", 0, "L", false, 0, "")
		pdf.CellFormat(140, 9, plain(name), "B", 0, "L", false, 0, "")
		pdf.CellFormat(32, 9, fmt.Sprintf("%d porsi", totals[name]), "B", 1, "R", false, 0, "")
	}
	pdf.Ln(6)
	heading("Yang keluar, urut jam", 13)
	pdf.Ln(1)
	for i, order := range orders {
		method := "ambil"
		if order.Method == "delivery" {
			method = "antar"
		}
		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(182, 7, plain(fmt.Sprintf("%s  %s  (%s)  %s", order.DueTime, order.CustomerName, method, order.Phone)), "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 10)
		var parts []string
		for _, item := range details[i] {
			part := fmt.Sprintf("%d x %s", item.Qty, item.Name)
			if item.Note != "" {
				part += " (" + item.Note + ")"
			}
			parts = append(parts, part)
		}
		for _, extra := range []string{strings.Join(parts, ", "), order.Address, order.Note} {
			if extra != "" {
				pdf.MultiCell(182, 5, plain(extra), "", "L", false)
			}
		}
		pdf.Line(14, pdf.GetY()+1, 196, pdf.GetY()+1)
		pdf.Ln(2)
	}
	if len(orders) == 0 {
		pdf.SetFont("Helvetica", "", 11)
		pdf.CellFormat(182, 8, "Belum ada pesanan di tanggal ini.", "", 1, "L", false, 0, "")
	}
	return pdfBytes(pdf)
}
