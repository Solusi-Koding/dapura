package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addPurchasePaymentRequestKey(ctx context.Context) error {
	for _, statement := range []string{
		`ALTER TABLE purchase_payments ADD COLUMN request_key TEXT`,
		`CREATE UNIQUE INDEX IF NOT EXISTS purchase_payments_request_key ON purchase_payments (request_key)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
