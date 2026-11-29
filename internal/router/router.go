package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/handler"
	mw "inventaris-lab/internal/middleware"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/response"
)

func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	api := app.Group("/api")
	api.Get("/status", func(c fiber.Ctx) error { return response.OK(c, fiber.Map{"status": "ok"}, "API berjalan") })

	// === Anggota 1: autentikasi ===
	ah := &handler.AuthHandler{DB: db, Cfg: cfg}
	api.Post("/auth/register", ah.Register)
	api.Post("/auth/login", ah.Login)
	api.Get("/auth/me", mw.Auth(cfg), ah.Me)

	admin := mw.HanyaPeran(model.RoleAdmin)

	// === Anggota 2: kategori ===
	kh := &handler.KategoriHandler{DB: db}
	k := api.Group("/kategori", mw.Auth(cfg))
	k.Get("/", kh.List)
	k.Get("/:id", kh.Get)
	k.Post("/", admin, kh.Create)
	k.Put("/:id", admin, kh.Update)
	k.Delete("/:id", admin, kh.Delete)

	// === Anggota 3: barang ===
	bh := &handler.BarangHandler{DB: db}
	b := api.Group("/barang", mw.Auth(cfg))
	b.Get("/", bh.List)
	b.Get("/:id", bh.Get)
	b.Post("/", admin, bh.Create)
	b.Put("/:id", admin, bh.Update)
	b.Delete("/:id", admin, bh.Delete)

	// === Anggota 4: peminjaman ===
	ph := &handler.PeminjamanHandler{DB: db}
	p := api.Group("/peminjaman", mw.Auth(cfg))
	p.Get("/", ph.List)
	p.Get("/:id", ph.Get)
	p.Post("/", mw.HanyaPeran(model.RoleUser), ph.Create)
	p.Put("/:id", admin, ph.Update)
	p.Delete("/:id", admin, ph.Delete)
}

