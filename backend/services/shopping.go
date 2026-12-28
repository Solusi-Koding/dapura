package services

import (
	"context"
	"sort"

	"go.laravel.com/db"
)

type ShoppingRow struct {
	IngredientID int64  `json:"ingredient_id"`
	Name         string `json:"name"`
	Unit         string `json:"unit"`
	PurchaseUnit string `json:"purchase_unit"`
	PackSize     int64  `json:"pack_size"`
	Need         int64  `json:"need"`
	Stock        int64  `json:"stock"`
	Buy          int64  `json:"buy"`
	Estimate     int64  `json:"estimate"`
}

// Shopping lists what the not-yet-cooked orders in a range need beyond current stock,
// in whole purchase units.
func Shopping(ctx context.Context, branchID int64, from, to string) ([]ShoppingRow, error) {
	type row struct {
		MenuID int64 `db:"menu_id"`
		Qty    int64 `db:"qty"`
		Yield  int64 `db:"batch_yield"`
	}
	items, err := db.Select[row](ctx, `
		SELECT i.menu_id, i.qty, m.batch_yield FROM order_items i
		JOIN orders o ON o.id = i.order_id JOIN menu_items m ON m.id = i.menu_id
		WHERE o.branch_id = ? AND o.due_date >= ? AND o.due_date <= ? AND o.status IN (?, ?)`,
		branchID, from, to, StatusNew, StatusConfirmed)
	if err != nil {
		return nil, err
	}
	recipes, err := Recipes(ctx)
	if err != nil {
		return nil, err
	}
	need := map[int64]int64{}
	for _, item := range items {
		for _, line := range recipes[item.MenuID] {
			need[line.IngredientID] += line.Need(item.Qty, item.Yield)
		}
	}
	ingredients, err := Ingredients(ctx)
	if err != nil {
		return nil, err
	}
	stock, err := StockByIngredient(ctx, branchID)
	if err != nil {
		return nil, err
	}
	out := []ShoppingRow{}
	for id, qty := range need {
		in := ingredients[id]
		short := qty - stock[id].Qty
		if short <= 0 {
			continue
		}
		buy := (short + in.PackSize - 1) / in.PackSize
		out = append(out, ShoppingRow{IngredientID: id, Name: in.Name, Unit: in.Unit, PurchaseUnit: in.PurchaseUnit, PackSize: in.PackSize,
			Need: qty, Stock: stock[id].Qty, Buy: buy, Estimate: buy * in.LastPrice})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
