package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/response"
)

type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

type registerReq struct {
	Nama     string `json:"nama" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var in registerReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	var n int64
	h.DB.Model(&model.User{}).Where("email = ?", in.Email).Count(&n)
	if n > 0 {
		return response.Invalid(c, map[string]string{"email": "sudah terdaftar"})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// Role SELALU user pada registrasi publik.
	u := model.User{Nama: in.Nama, Email: in.Email, Password: string(hash), Role: model.RoleUser}
	if err := h.DB.Create(&u).Error; err != nil {
		return err
	}
	return response.Created(c, u, "Registrasi berhasil")
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var in loginReq
	if done, err := bindValid(c, &in); done {
		return err
	}
	var u model.User
	if err := h.DB.Where("email = ?", in.Email).First(&u).Error; err != nil ||
		bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)) != nil {
		return response.Fail(c, 401, "Email atau kata sandi salah")
	}
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": u.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		return err
	}
	return response.OK(c, fiber.Map{"token": tok, "user": u}, "Login berhasil")
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	var u model.User
	if err := h.DB.First(&u, c.Locals("userID")).Error; err != nil {
		return response.Fail(c, 404, "Pengguna tidak ditemukan")
	}
	return response.OK(c, u, "Profil")
}
