package model

import "time"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Email     string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"size:255;not null" json:"-"`
	Role      string    `gorm:"size:20;not null;default:user" json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Kategori struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;uniqueIndex;not null" json:"nama"`
	Deskripsi string    `gorm:"size:255" json:"deskripsi"`
	CreatedAt time.Time `json:"created_at"`
}

type Barang struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Kode       string    `gorm:"size:50;uniqueIndex;not null" json:"kode"`
	Nama       string    `gorm:"size:150;not null" json:"nama"`
	Stok       int       `gorm:"not null;default:0" json:"stok"`
	KategoriID uint      `gorm:"not null;index" json:"kategori_id"`
	Kategori   Kategori  `json:"kategori"`
	CreatedAt  time.Time `json:"created_at"`
}

type Peminjaman struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	User      User      `json:"user"`
	BarangID  uint      `gorm:"not null;index" json:"barang_id"`
	Barang    Barang    `json:"barang"`
	Jumlah    int       `gorm:"not null" json:"jumlah"`
	Status    string    `gorm:"size:20;not null;default:dipinjam" json:"status"`
	Catatan   string    `gorm:"size:255" json:"catatan"`
	CreatedAt time.Time `json:"created_at"`
}
