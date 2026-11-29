# Inventaris Laboratorium

Aplikasi web full-stack pencatatan inventaris dan peminjaman barang laboratorium.
Backend: Go Fiber v3 + GORM + JWT. Frontend: HTML/CSS/JavaScript biasa.

## Anggota dan Job Desk
| Nama | NIM | Job desk | Endpoint / halaman |
|------|-----|----------|--------------------|
| Refan Nur Chandra | H1H0240xx | Autentikasi, middleware | `/api/auth/*`, halaman login & registrasi |
| Javier Anthonio Justiansah | H1H024026 | CRUD Kategori | `/api/kategori`, halaman Kategori |
| David Ananta Nugraha | H1H024025 | CRUD Barang (Preload, pagination, search) | `/api/barang`, halaman Barang |
| Aditia Wahyu Nugraha | H1H024014 | CRUD Peminjaman (transaksi stok), integrasi frontend | `/api/peminjaman`, halaman Peminjaman |

## Teknologi
Go, Fiber v3, GORM, MySQL/PostgreSQL, go-playground/validator, golang-jwt v5, bcrypt, JavaScript.

## Cara Menjalankan
```bash
cp .env.example .env        # isi DB_DSN dan JWT_SECRET (openssl rand -hex 32)
go mod tidy
go run ./cmd/api
# frontend (terminal lain)
cd web && python3 -m http.server 5500
```

## URL Deployment
https://cc3.athafa.cloud/
## Akun Uji (demo)
| Role | Email | Password |
|------|-------|----------|
| admin | admin@example.com | admin123 |
| user | (daftar lewat halaman registrasi) | |

## Dokumentasi API
| Method | Endpoint | Keterangan | Auth | Role |
|--------|----------|-----------|------|------|
| GET | /api/status | Cek status | - | - |
| POST | /api/auth/register | Registrasi (role selalu user) | - | - |
| POST | /api/auth/login | Login, dapat JWT | - | - |
| GET | /api/auth/me | Profil | Ya | semua |
| GET | /api/kategori, /:id | Daftar (page, limit, q) / detail | Ya | semua |
| POST/PUT/DELETE | /api/kategori(/:id) | Ubah data | Ya | admin |
| GET | /api/barang, /:id | Daftar (page, limit, q, kategori_id) / detail | Ya | semua |
| POST/PUT/DELETE | /api/barang(/:id) | Ubah data | Ya | admin |
| GET | /api/peminjaman, /:id | Admin: semua, user: milik sendiri | Ya | semua |
| POST | /api/peminjaman | Pinjam barang (stok berkurang) | Ya | semua |
| PUT/DELETE | /api/peminjaman/:id | Ubah status / hapus | Ya | admin |

## Video
https://drive.google.com/drive/folders/19l-uDtx2Tn20yRjB-vVPKx7cda8FSDNG
