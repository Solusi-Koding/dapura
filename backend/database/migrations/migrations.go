package migrations

import (
	"go.laravel.com/db"

	"dapura/site"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_business_tables", Run: createBusinessTables},
	{Name: "0001_01_01_000003_create_accounting_tables", Run: createAccountingTables},
	{Name: "2026_12_25_000001_create_kitchen_tables", Run: createKitchenTables},
	{Name: "2026_12_26_000001_add_purchase_payment_request_key", Run: addPurchasePaymentRequestKey},
	{Name: "2026_12_26_100000_create_site_tables", Run: site.Migrate},
}
