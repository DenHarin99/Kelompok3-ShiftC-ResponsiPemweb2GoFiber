package handler

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/model"
	"inventaris-lab/internal/response"
)

type KategoriHandler struct{ DB *gorm.DB }

type kategoriReq struct {
	Nama      string `json:"nama" validate:"required,min=2,max=100"`
	Deskripsi string `json:"deskripsi" validate:"max=255"`
}

func (h *KategoriHandler) List(c fiber.Ctx) error {
	page, limit, off := paging(c)
	q := h.DB.Model(&model.Kategori{})
	if s := c.Query("q"); s != "" {
		q = q.Where("nama LIKE ?", "%"+s+"%")
	}
	var total int64
	q.Count(&total)
	var data []model.Kategori
	if err := q.Order("id DESC").Limit(limit).Offset(off).Find(&data).Error; err != nil {
		return err
	}
	return response.Paged(c, data, page, limit, total)
}

func (h *KategoriHandler) Get(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var k model.Kategori
	if err := h.DB.First(&k, id).Error; err != nil {
		return response.Fail(c, 404, "Kategori tidak ditemukan")
	}
	return response.OK(c, k, "Detail kategori")
}

func (h *KategoriHandler) Create(c fiber.Ctx) error {
	var in kategoriReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	k := model.Kategori{Nama: in.Nama, Deskripsi: in.Deskripsi}
	if err := h.DB.Create(&k).Error; err != nil {
		return response.Fail(c, 409, "Nama kategori sudah dipakai")
	}
	return response.Created(c, k, "Kategori dibuat")
}

func (h *KategoriHandler) Update(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var k model.Kategori
	if err := h.DB.First(&k, id).Error; err != nil {
		return response.Fail(c, 404, "Kategori tidak ditemukan")
	}
	var in kategoriReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	k.Nama, k.Deskripsi = in.Nama, in.Deskripsi
	if err := h.DB.Save(&k).Error; err != nil {
		return response.Fail(c, 409, "Nama kategori sudah dipakai")
	}
	return response.OK(c, k, "Kategori diperbarui")
}

func (h *KategoriHandler) Delete(c fiber.Ctx) error {
	id, ok := idParam(c)
	if !ok {
		return response.Fail(c, 400, "ID tidak valid")
	}
	var n int64
	h.DB.Model(&model.Barang{}).Where("kategori_id = ?", id).Count(&n)
	if n > 0 {
		return response.Fail(c, 409, "Kategori masih dipakai oleh barang")
	}
	res := h.DB.Delete(&model.Kategori{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return response.Fail(c, 404, "Kategori tidak ditemukan")
	}
	return response.OK(c, nil, "Kategori dihapus")
}
