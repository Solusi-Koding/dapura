package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"dapura/models"
	"dapura/services"
)

const DemoPassword = "umkm2026"

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := services.InstallChart(ctx, services.Chart()); err != nil {
		return err
	}
	existing, err := db.Table("branches").Count(ctx)
	if err != nil || existing > 0 {
		return err
	}

	now := time.Now()
	if err := db.Table("company_settings").Insert(ctx, db.Values{
		"business_name": "Dapur Bu Ratna", "tagline": "Nasi box, mie ayam, kue, dan jajan pasar rumahan",
		"description": "Dimasak di hari yang Anda pilih. Pesan dulu, kami siapkan.",
		"address":     "Jl. Kalpataru No. 18", "city": "Malang", "whatsapp": "6281200000001",
		"bank_name": "BCA", "bank_account_number": "0000000000", "bank_account_holder": "Contoh Rekening Demo",
		"receipt_footer": "Terima kasih, selamat menikmati.", "created_at": now, "updated_at": now,
	}); err != nil {
		return err
	}
	branches := map[string]int64{}
	for _, b := range []struct {
		code, name, address string
		main                bool
	}{{"PST", "Dapur Lowokwaru", "Jl. Kalpataru No. 18, Lowokwaru", true}, {"CB2", "Dapur Sawojajar", "Jl. Danau Toba Blok C2, Sawojajar", false}} {
		id, err := db.Table("branches").InsertGetID(ctx, db.Values{
			"code": b.code, "name": b.name, "address": b.address, "city": "Malang", "is_main": b.main, "is_active": true, "created_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		branches[b.code] = id
	}
	password, err := hash.Make(ctx, DemoPassword)
	if err != nil {
		return err
	}
	for _, u := range []struct{ name, email, role, branch string }{
		{"Bu Ratna", "owner@dapura.test", models.RoleOwner, ""},
		{"Sari (admin Lowokwaru)", "admin@dapura.test", models.RoleBranchAdmin, "PST"},
		{"Dewi (dapur Sawojajar)", "staf@dapura.test", models.RoleStaff, "CB2"},
	} {
		var branch *int64
		if id, ok := branches[u.branch]; ok {
			branch = &id
		}
		if err := db.Table("users").Insert(ctx, db.Values{
			"name": u.name, "email": u.email, "role": u.role, "branch_id": branch, "is_active": true,
			"password": password, "created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return kitchen(ctx, branches["PST"], branches["CB2"])
}
