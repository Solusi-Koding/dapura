package routes

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"dapura/handlers/admin"
	authhandler "dapura/handlers/auth"
	"dapura/handlers/public"
	"dapura/models"
	"dapura/site"
)

// active also ends access for staff who were deactivated while still logged in.
func active() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil || !user.IsActive {
			return web.Abort(http.StatusUnauthorized)
		}
		return next(r)
	})
}

func requireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(http.StatusUnauthorized)
		}
		if !slices.Contains(roles, user.Role) {
			return admin.Forbidden()
		}
		return next(r)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/public/profile", public.Profile)
	route.Get("/public/menu", public.Menu)
	route.Get("/public/media/{file}", public.Media)
	route.Get("/public/orders/{token}", public.Track).Middleware(middleware.ThrottlePerMinute(60).WithBucket("track"))
	route.Post("/public/orders", public.CreateOrder).Middleware(middleware.ThrottlePerHour(10).WithBucket("public-order"))

	route.Post("/auth/login", authhandler.Login).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
	route.Post("/auth/logout", authhandler.Logout)
	route.Middleware(auth.Authenticate{}, active()).Get("/auth/me", authhandler.Me)

	staff := route.Prefix("/admin").Middleware(auth.Authenticate{}, active())
	staff.Get("/branches", admin.ListBranches)
	staff.Get("/accounts", admin.ListAccounts)
	staff.Get("/settings", admin.GetSettings)
	staff.Get("/cash", admin.ListCash)
	staff.Post("/cash", admin.CreateCash)
	staff.Get("/day", admin.Day)
	staff.Get("/menu", admin.ListMenu)
	staff.Get("/ingredients", admin.ListIngredients)
	staff.Get("/ingredients/{id}/moves", admin.ListMoves)
	staff.Post("/ingredients/{id}/{action}", admin.StockAction)
	staff.Get("/purchases", admin.ListPurchases)
	staff.Post("/purchases", admin.CreatePurchase)
	staff.Get("/shopping", admin.Shopping)
	staff.Get("/orders", admin.ListOrders)
	staff.Post("/orders", admin.CreateOrder)
	staff.Get("/orders/{id}", admin.ShowOrder)
	staff.Put("/orders/{id}", admin.UpdateOrder)
	staff.Post("/orders/{id}/status", admin.MoveOrder)
	staff.Post("/orders/{id}/payments", admin.CreatePayment)
	staff.Get("/orders/{id}/receipt.pdf", admin.ReceiptPDF)
	staff.Get("/orders/{id}/labels.pdf", admin.LabelsPDF)
	staff.Get("/production.pdf", admin.ProductionPDF)
	staff.Post("/production", admin.Produce)

	manager := staff.Middleware(requireRole(models.RoleOwner, models.RoleBranchAdmin))
	manager.Post("/cash/{id}/void", admin.VoidCash)
	manager.Post("/transfers", admin.CreateTransfer)
	manager.Post("/menu", admin.SaveMenu)
	manager.Put("/menu/{id}", admin.SaveMenu)
	manager.Post("/menu/{id}/photo", admin.UploadPhoto)
	manager.Post("/ingredients", admin.SaveIngredient)
	manager.Put("/ingredients/{id}", admin.SaveIngredient)
	manager.Post("/purchases/{id}/pay", admin.PayPurchase)
	manager.Post("/payments/{id}/void", admin.VoidPayment)
	manager.Get("/wages", admin.Wages)
	manager.Post("/wages", admin.PayWages)
	manager.Get("/reports", admin.Reports)
	manager.Get("/ledger", admin.Ledger)
	manager.Get("/journals", admin.ListJournals)
	manager.Get("/journals/export", admin.ExportLedger)
	manager.Get("/journals/{id}", admin.GetJournal)
	manager.Get("/closings", admin.ListClosings)

	owner := staff.Middleware(requireRole(models.RoleOwner))
	owner.Post("/journals", admin.CreateJournal)
	owner.Post("/journals/{id}/void", admin.VoidJournal)
	owner.Post("/closings", admin.CloseMonth)
	owner.Delete("/closings/{month}", admin.ReopenMonth)
	owner.Post("/accounts", admin.CreateAccount)
	owner.Put("/accounts/{id}", admin.UpdateAccount)
	owner.Post("/branches", admin.CreateBranch)
	owner.Put("/branches/{id}", admin.UpdateBranch)
	owner.Get("/users", admin.ListUsers)
	owner.Post("/users", admin.CreateUser)
	owner.Put("/users/{id}", admin.UpdateUser)
	owner.Put("/settings", admin.UpdateSettings)
	owner.Get("/backup", admin.Backup)
	site.Routes(route, owner, site.Options{Required: SiteRequired})
}
