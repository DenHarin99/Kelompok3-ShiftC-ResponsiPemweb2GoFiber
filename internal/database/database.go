package database

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
)

func Connect(cfg *config.Config) *gorm.DB {
	var dial gorm.Dialector
	if cfg.DBDriver == "postgres" {
		dial = postgres.Open(cfg.DBDSN)
	} else {
		dial = mysql.Open(cfg.DBDSN)
	}
	db, err := gorm.Open(dial, &gorm.Config{})
	if err != nil {
		log.Fatal("gagal konek database: ", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Kategori{}, &model.Barang{}, &model.Peminjaman{}); err != nil {
		log.Fatal("gagal migrasi: ", err)
	}
	seedAdmin(db, cfg)
	return db
}

func seedAdmin(db *gorm.DB, cfg *config.Config) {
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		return
	}
	var n int64
	db.Model(&model.User{}).Where("email = ?", cfg.AdminEmail).Count(&n)
	if n > 0 {
		return
	}
	h, _ := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	db.Create(&model.User{Nama: "Admin", Email: cfg.AdminEmail, Password: string(h), Role: model.RoleAdmin})
}
