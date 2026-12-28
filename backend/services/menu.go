package services

import (
	"context"

	"go.laravel.com/db"
)

type MenuItem struct {
	ID           int64  `db:"id" json:"id"`
	Name         string `db:"name" json:"name"`
	Category     string `db:"category" json:"category"`
	Description  string `db:"description" json:"description"`
	Photo        string `db:"photo" json:"photo"`
	StorageNote  string `db:"storage_note" json:"storage_note"`
	Price        int64  `db:"price" json:"price"`
	MinOrder     int64  `db:"min_order" json:"min_order"`
	LeadDays     int    `db:"lead_days" json:"lead_days"`
	BatchYield   int64  `db:"batch_yield" json:"batch_yield"`
	LabourCost   int64  `db:"labour_cost" json:"labour_cost"`
	TargetMargin int64  `db:"target_margin" json:"target_margin"`
	IsActive     bool   `db:"is_active" json:"is_active"`
}

type RecipeLine struct {
	MenuID       int64 `db:"menu_id" json:"-"`
	IngredientID int64 `db:"ingredient_id" json:"ingredient_id"`
	Qty          int64 `db:"qty" json:"qty"`
	PerPortion   bool  `db:"per_portion" json:"per_portion"`
}

// Need is how much of a recipe line qty portions consume, rounded up to whole units.
func (l RecipeLine) Need(portions, batchYield int64) int64 {
	if l.PerPortion {
		return l.Qty * portions
	}
	return (l.Qty*portions + batchYield - 1) / batchYield
}

func Recipes(ctx context.Context) (map[int64][]RecipeLine, error) {
	rows, err := db.Select[RecipeLine](ctx, "SELECT menu_id, ingredient_id, qty, per_portion FROM recipe_lines ORDER BY id")
	if err != nil {
		return nil, err
	}
	out := map[int64][]RecipeLine{}
	for _, row := range rows {
		out[row.MenuID] = append(out[row.MenuID], row)
	}
	return out, nil
}

func Ingredients(ctx context.Context) (map[int64]Ingredient, error) {
	rows, err := db.Select[Ingredient](ctx, "SELECT * FROM ingredients ORDER BY name")
	if err != nil {
		return nil, err
	}
	out := map[int64]Ingredient{}
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}

// StockByIngredient sums stock for one branch, or all of them when branchID is 0.
func StockByIngredient(ctx context.Context, branchID int64) (map[int64]Stock, error) {
	type row struct {
		ID    int64 `db:"ingredient_id"`
		Qty   int64 `db:"qty"`
		Value int64 `db:"value"`
	}
	rows, err := db.Select[row](ctx, "SELECT ingredient_id, SUM(qty) AS qty, SUM(value) AS value FROM stocks WHERE (? = 0 OR branch_id = ?) GROUP BY ingredient_id", branchID, branchID)
	if err != nil {
		return nil, err
	}
	out := map[int64]Stock{}
	for _, r := range rows {
		out[r.ID] = Stock{Qty: r.Qty, Value: r.Value}
	}
	return out, nil
}

type Costing struct {
	Cost           int64 `json:"cost"`
	Margin         int64 `json:"margin"`
	SuggestedPrice int64 `json:"suggested_price"`
	BelowTarget    bool  `json:"below_target"`
}

// CostOf prices one portion at the moving average, falling back to the last purchase price
// for ingredients that are out of stock.
func CostOf(item MenuItem, recipe []RecipeLine, ingredients map[int64]Ingredient, stock map[int64]Stock) Costing {
	var batch, portion float64
	for _, line := range recipe {
		in := ingredients[line.IngredientID]
		unit := float64(in.LastPrice) / float64(max(in.PackSize, 1))
		if s := stock[line.IngredientID]; s.Qty > 0 {
			unit = float64(s.Value) / float64(s.Qty)
		}
		if line.PerPortion {
			portion += unit * float64(line.Qty)
		} else {
			batch += unit * float64(line.Qty)
		}
	}
	c := Costing{Cost: int64(batch/float64(max(item.BatchYield, 1))+portion+0.999999) + item.LabourCost}
	if item.Price > 0 {
		c.Margin = (item.Price - c.Cost) * 100 / item.Price
	}
	if item.TargetMargin < 100 {
		keep := 100 - item.TargetMargin
		price := (c.Cost*100 + keep - 1) / keep
		c.SuggestedPrice = (price + 499) / 500 * 500
	}
	c.BelowTarget = len(recipe) > 0 && (item.Price-c.Cost)*100 < item.TargetMargin*item.Price
	return c
}
