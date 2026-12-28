package admin

import (
	"net/http"

	"go.laravel.com/web"

	"dapura/handlers/pdfutil"
	"dapura/services"
)

func ReceiptPDF(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	data, err := services.ReceiptPDF(r, order, scheme+"://"+r.Host+"/pesanan/"+order.Token)
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("nota-"+order.Number+".pdf", data, false)
}

func LabelsPDF(r *web.Request) *web.Response {
	order, res := loadOrder(r)
	if res != nil {
		return res
	}
	data, err := services.LabelsPDF(r, order)
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("label-"+order.Number+".pdf", data, false)
}

func ProductionPDF(r *web.Request) *web.Response {
	date := r.URL.Query().Get("date")
	if !services.ValidDate(date) {
		return web.Invalid("date", "Tanggal tidak valid.")
	}
	branch, err := WriteBranch(r, ReadBranch(r))
	if err != nil {
		return Fail(err)
	}
	if !CanAccess(r, branch) {
		return web.Abort(http.StatusForbidden)
	}
	data, err := services.ProductionPDF(r, branch, date)
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("produksi-"+date+".pdf", data, false)
}
