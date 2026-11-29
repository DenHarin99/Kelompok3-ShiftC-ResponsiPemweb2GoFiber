package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"inventaris-lab/internal/model"
	"inventaris-lab/internal/response"
)

type PeminjamanHandler struct{ DB *gorm.DB }

var (
	errBarangTidakAda = errors.New("barang tidak ditemukan")
	errStokKurang     = errors.New("stok tidak cukup")
)

type pinjamReq struct {
	BarangID uint   `json:"barang_id" validate:"required,gt=0"`
	Jumlah   int    `json:"jumlah" validate:"required,gt=0"`
	Catatan  string `json:"catatan" validate:"max=255"`
}

type statusReq struct {
	Status  string `json:"status" validate:"required,oneof=dipinjam dikembalikan"`
	Catatan string `json:"catatan" validate:"max=255"`
}

func (h *PeminjamanHandler) base(c fiber.Ctx) *gorm.DB {
	q := h.DB.Model(&model.Peminjaman{})
	// user biasa hanya melihat peminjamannya sendiri
	if c.Locals("role") != model.RoleAdmin {
		q = q.Where("user_id = ?", c.Locals("userID"))
	}
	return q
}

func (h *PeminjamanHandler) List(c fiber.Ctx) error {
	page, limit, off := paging(c)

	q := h.base(c)

	// Filter berdasarkan status
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}

	// Pencarian berdasarkan nama peminjam,
	// nama barang, catatan, atau status.
	if keyword := c.Query("q"); keyword != "" {
		search := "%" + keyword + "%"

		userIDs := h.DB.Model(&model.User{}).
			Select("id").
			Where("nama LIKE ?", search)

		barangIDs := h.DB.Model(&model.Barang{}).
			Select("id").
			Where("nama LIKE ?", search)

		q = q.Where(
			"user_id IN (?) OR barang_id IN (?) OR catatan LIKE ? OR status LIKE ?",
			userIDs,
			barangIDs,
			search,
			search,
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return err
	}

	var data []model.Peminjaman

	if err := q.
		Preload("Barang").
		Preload("User").
		Order("id DESC").
		Limit(limit).
		Offset(off).
		Find(&data).Error; err != nil {
		return err
	}

	return response.Paged(c, data, page, limit, total)
}

func (h *PeminjamanHandler) Get(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var p model.Peminjaman
	if err := h.base(c).Preload("Barang").Preload("User").First(&p, id).Error; err != nil {
		return response.Fail(c, 404, "Peminjaman tidak ditemukan")
	}
	return response.OK(c, p, "Detail peminjaman")
}

func (h *PeminjamanHandler) Create(c fiber.Ctx) error {
	var in pinjamReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	var p model.Peminjaman
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var b model.Barang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&b, in.BarangID).Error; err != nil {
			return errBarangTidakAda
		}
		if b.Stok < in.Jumlah {
			return errStokKurang
		}
		if err := tx.Model(&model.Barang{}).Where("id = ?", b.ID).
			Update("stok", gorm.Expr("stok - ?", in.Jumlah)).Error; err != nil {
			return err
		}
		p = model.Peminjaman{UserID: c.Locals("userID").(uint), BarangID: b.ID,
			Jumlah: in.Jumlah, Catatan: in.Catatan, Status: "dipinjam"}
		return tx.Create(&p).Error
	})
	if errors.Is(err, errBarangTidakAda) {
		return response.Invalid(c, map[string]string{"barang_id": "barang tidak ditemukan"})
	}
	if errors.Is(err, errStokKurang) {
		return response.Invalid(c, map[string]string{"jumlah": "melebihi stok tersedia"})
	}
	if err != nil {
		return err
	}
	h.DB.Preload("Barang").Preload("User").First(&p, p.ID)
	return response.Created(c, p, "Peminjaman dicatat")
}

// Update: admin mengubah status (dipinjam/dikembalikan); stok disesuaikan.

func (h *PeminjamanHandler) Update(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}

	var in statusReq
	if done, err := bindValid(c, &in); done {
		return err
	}

	var p model.Peminjaman

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&p, id).Error; err != nil {
			return err
		}

		if p.Status != in.Status {
			var b model.Barang

			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&b, p.BarangID).Error; err != nil {
				return errBarangTidakAda
			}

			delta := p.Jumlah

			if in.Status == "dipinjam" {
				if b.Stok < p.Jumlah {
					return errStokKurang
				}
				delta = -p.Jumlah
			}

			if err := tx.Model(&model.Barang{}).
				Where("id = ?", b.ID).
				Update("stok", gorm.Expr("stok + ?", delta)).Error; err != nil {
				return err
			}
		}

		p.Status = in.Status
		p.Catatan = in.Catatan

		return tx.Omit("User", "Barang").Save(&p).Error
	})

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.Fail(c, 404, "Peminjaman tidak ditemukan")
	}

	if errors.Is(err, errBarangTidakAda) {
		return response.Fail(c, 404, "Barang tidak ditemukan")
	}

	if errors.Is(err, errStokKurang) {
		return response.Invalid(c, map[string]string{
			"status": "Stok habis. Barang tidak dapat dipinjam kembali.",
		})
	}

	if err != nil {
		return err
	}

	h.DB.Preload("Barang").Preload("User").First(&p, p.ID)

	return response.OK(c, p, "Peminjaman diperbarui")
}



func (h *PeminjamanHandler) Delete(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}

	var p model.Peminjaman

	if err := h.DB.First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Fail(c, 404, "Peminjaman tidak ditemukan")
		}
		return err
	}

	if p.Status == "dipinjam" {
		return response.Invalid(c, map[string]string{
			"status": "Peminjaman masih aktif. Kembalikan barang terlebih dahulu sebelum menghapus data.",
		})
	}

	if err := h.DB.Delete(&p).Error; err != nil {
		return err
	}

	return response.OK(c, nil, "Peminjaman berhasil dihapus")
}
