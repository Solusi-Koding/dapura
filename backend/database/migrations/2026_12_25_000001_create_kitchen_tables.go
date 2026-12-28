package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createKitchenTables(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE ingredients (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			unit TEXT NOT NULL,
			purchase_unit TEXT NOT NULL,
			pack_size INTEGER NOT NULL CHECK (pack_size > 0),
			min_stock INTEGER NOT NULL DEFAULT 0,
			last_price INTEGER NOT NULL DEFAULT 0,
			prev_price INTEGER NOT NULL DEFAULT 0,
			is_active INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE stocks (
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			ingredient_id INTEGER NOT NULL REFERENCES ingredients(id),
			qty INTEGER NOT NULL DEFAULT 0 CHECK (qty >= 0),
			value INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (branch_id, ingredient_id))`,
		`CREATE TABLE stock_moves (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			ingredient_id INTEGER NOT NULL REFERENCES ingredients(id),
			move_date TEXT NOT NULL,
			kind TEXT NOT NULL,
			qty INTEGER NOT NULL,
			value INTEGER NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			ref_id INTEGER,
			created_by INTEGER,
			request_key TEXT UNIQUE)`,
		`CREATE INDEX stock_moves_item ON stock_moves (ingredient_id, branch_id, id)`,
		`CREATE TABLE purchases (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			number TEXT NOT NULL UNIQUE,
			purchase_date TEXT NOT NULL,
			supplier TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL,
			total INTEGER NOT NULL,
			paid INTEGER NOT NULL DEFAULT 0,
			created_by INTEGER,
			request_key TEXT UNIQUE)`,
		`CREATE TABLE purchase_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			purchase_id INTEGER NOT NULL REFERENCES purchases(id),
			ingredient_id INTEGER NOT NULL REFERENCES ingredients(id),
			qty INTEGER NOT NULL,
			total INTEGER NOT NULL,
			expiry_date TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE purchase_payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			purchase_id INTEGER NOT NULL REFERENCES purchases(id),
			pay_date TEXT NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id),
			amount INTEGER NOT NULL,
			created_by INTEGER)`,
		`CREATE TABLE menu_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			category TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			photo TEXT NOT NULL DEFAULT '',
			storage_note TEXT NOT NULL DEFAULT '',
			price INTEGER NOT NULL,
			min_order INTEGER NOT NULL DEFAULT 1,
			lead_days INTEGER NOT NULL DEFAULT 0,
			batch_yield INTEGER NOT NULL DEFAULT 1 CHECK (batch_yield > 0),
			labour_cost INTEGER NOT NULL DEFAULT 0,
			target_margin INTEGER NOT NULL DEFAULT 35,
			is_active INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE menu_capacities (
			menu_id INTEGER NOT NULL REFERENCES menu_items(id),
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			capacity INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (menu_id, branch_id))`,
		`CREATE TABLE recipe_lines (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			menu_id INTEGER NOT NULL REFERENCES menu_items(id),
			ingredient_id INTEGER NOT NULL REFERENCES ingredients(id),
			qty INTEGER NOT NULL CHECK (qty > 0),
			per_portion INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			number TEXT NOT NULL UNIQUE,
			token TEXT NOT NULL UNIQUE,
			customer_name TEXT NOT NULL,
			phone TEXT NOT NULL,
			method TEXT NOT NULL,
			order_date TEXT NOT NULL,
			due_date TEXT NOT NULL,
			due_time TEXT NOT NULL,
			address TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			delivery_fee INTEGER NOT NULL DEFAULT 0,
			discount INTEGER NOT NULL DEFAULT 0,
			subtotal INTEGER NOT NULL,
			total INTEGER NOT NULL,
			paid INTEGER NOT NULL DEFAULT 0,
			pay_due_date TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			source TEXT NOT NULL,
			override_reason TEXT NOT NULL DEFAULT '',
			cancel_reason TEXT NOT NULL DEFAULT '',
			produced_date TEXT NOT NULL DEFAULT '',
			delivered_date TEXT NOT NULL DEFAULT '',
			created_by INTEGER,
			request_key TEXT UNIQUE)`,
		`CREATE INDEX orders_due ON orders (branch_id, due_date, status)`,
		`CREATE TABLE order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL REFERENCES orders(id),
			menu_id INTEGER NOT NULL REFERENCES menu_items(id),
			name TEXT NOT NULL,
			price INTEGER NOT NULL,
			qty INTEGER NOT NULL CHECK (qty > 0),
			note TEXT NOT NULL DEFAULT '',
			cost INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL REFERENCES orders(id),
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			pay_date TEXT NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id),
			amount INTEGER NOT NULL CHECK (amount > 0),
			voided_at TEXT NOT NULL DEFAULT '',
			created_by INTEGER,
			request_key TEXT UNIQUE)`,
		`CREATE TABLE wage_payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			branch_id INTEGER NOT NULL REFERENCES branches(id),
			pay_date TEXT NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id),
			amount INTEGER NOT NULL,
			created_by INTEGER,
			request_key TEXT UNIQUE)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
