package handler

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/model"
	"inventaris-lab/internal/response"
)

type BarangHandler struct{ DB *gorm.DB }

type barangReq struct {
	Kode       string `json:"kode" validate:"required,min=2,max=50"`
	Nama       string `json:"nama" validate:"required,min=2,max=150"`
	Stok       int    `json:"stok" validate:"gte=0"`
	KategoriID uint   `json:"kategori_id" validate:"required,gt=0"`
}

func (h *BarangHandler) List(c fiber.Ctx) error {
	page, limit, off := paging(c)
	q := h.DB.Model(&model.Barang{})
	if s := c.Query("q"); s != "" {
		q = q.Where("nama LIKE ? OR kode LIKE ?", "%"+s+"%", "%"+s+"%")
	}
	if k := c.Query("kategori_id"); k != "" {
		q = q.Where("kategori_id = ?", k)
	}
	var total int64
	q.Count(&total)
	var data []model.Barang
	if err := q.Preload("Kategori").Order("id DESC").Limit(limit).Offset(off).Find(&data).Error; err != nil {
		return err
	}
	return response.Paged(c, data, page, limit, total)
}

func (h *BarangHandler) Get(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var b model.Barang
	if err := h.DB.Preload("Kategori").First(&b, id).Error; err != nil {
		return response.Fail(c, 404, "Barang tidak ditemukan")
	}
	return response.OK(c, b, "Detail barang")
}

func (h *BarangHandler) kategoriAda(id uint) bool {
	var n int64
	h.DB.Model(&model.Kategori{}).Where("id = ?", id).Count(&n)
	return n > 0
}

func (h *BarangHandler) Create(c fiber.Ctx) error {
	var in barangReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	if !h.kategoriAda(in.KategoriID) {
		return response.Invalid(c, map[string]string{"kategori_id": "kategori tidak ditemukan"})
	}
	b := model.Barang{Kode: in.Kode, Nama: in.Nama, Stok: in.Stok, KategoriID: in.KategoriID}
	if err := h.DB.Create(&b).Error; err != nil {
		return response.Fail(c, 409, "Kode barang sudah dipakai")
	}
	h.DB.Preload("Kategori").First(&b, b.ID)
	return response.Created(c, b, "Barang dibuat")
}

func (h *BarangHandler) Update(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var b model.Barang
	if err := h.DB.First(&b, id).Error; err != nil {
		return response.Fail(c, 404, "Barang tidak ditemukan")
	}
	var in barangReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	if !h.kategoriAda(in.KategoriID) {
		return response.Invalid(c, map[string]string{"kategori_id": "kategori tidak ditemukan"})
	}
	b.Kode, b.Nama, b.Stok, b.KategoriID = in.Kode, in.Nama, in.Stok, in.KategoriID
	if err := h.DB.Omit("Kategori").Save(&b).Error; err != nil {
		return response.Fail(c, 409, "Kode barang sudah dipakai")
	}
	h.DB.Preload("Kategori").First(&b, b.ID)
	return response.OK(c, b, "Barang diperbarui")
}

func (h *BarangHandler) Delete(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var n int64
	h.DB.Model(&model.Peminjaman{}).Where("barang_id = ?", id).Count(&n)
	if n > 0 {
		return response.Fail(c, 409, "Barang memiliki riwayat peminjaman")
	}
	res := h.DB.Delete(&model.Barang{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return response.Fail(c, 404, "Barang tidak ditemukan")
	}
	return response.OK(c, nil, "Barang dihapus")
}
