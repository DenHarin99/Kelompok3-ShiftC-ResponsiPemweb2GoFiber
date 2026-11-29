package response

import "github.com/gofiber/fiber/v3"

func OK(c fiber.Ctx, data any, msg string) error {
	return c.Status(200).JSON(fiber.Map{"success": true, "message": msg, "data": data})
}

func Created(c fiber.Ctx, data any, msg string) error {
	return c.Status(201).JSON(fiber.Map{"success": true, "message": msg, "data": data})
}

func Paged(c fiber.Ctx, data any, page, limit int, total int64) error {
	return c.Status(200).JSON(fiber.Map{"success": true, "data": data,
		"meta": fiber.Map{"page": page, "limit": limit, "total": total}})
}

func Fail(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"success": false, "message": msg})
}

func Invalid(c fiber.Ctx, errs map[string]string) error {
	return c.Status(422).JSON(fiber.Map{"success": false, "message": "Validasi gagal", "errors": errs})
}
