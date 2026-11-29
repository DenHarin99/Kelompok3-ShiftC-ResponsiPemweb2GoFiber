package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/response"
)

func Auth(cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			return response.Fail(c, 401, "Token tidak ada")
		}
		tok, err := jwt.Parse(strings.TrimPrefix(h, "Bearer "),
			func(t *jwt.Token) (any, error) { return []byte(cfg.JWTSecret), nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || !tok.Valid {
			return response.Fail(c, 401, "Token tidak valid atau kedaluwarsa")
		}
		claims := tok.Claims.(jwt.MapClaims)
		sub, _ := claims["sub"].(float64)
		role, _ := claims["role"].(string)
		c.Locals("userID", uint(sub))
		c.Locals("role", role)
		return c.Next()
	}
}

// HanyaPeran HARUS ditulis SEBELUM handler pada route.
func HanyaPeran(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		r, _ := c.Locals("role").(string)
		for _, allowed := range roles {
			if r == allowed {
				return c.Next()
			}
		}
		return response.Fail(c, 403, "Anda tidak memiliki akses")
	}
}
