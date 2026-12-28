package admin

import (
	"encoding/json"
	"io"

	"go.laravel.com/web"

	"dapura/services"
)

// decodeJSON reads a bounded JSON body for the nested payloads the orders and recipes use.
func decodeJSON(r *web.Request, dst any) error {
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(dst); err != nil {
		return services.Problem("form", "Data yang dikirim tidak bisa dibaca.")
	}
	return nil
}
