package handler

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/response"
)

var validate = func() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})
	return v
}()

// bindValid: done=true berarti respons error sudah dikirim, handler harus return err.
func bindValid(c fiber.Ctx, in any) (done bool, err error) {
	if e := c.Bind().Body(in); e != nil {
		return true, response.Fail(c, 400, "Body request tidak valid")
	}
	if e := validate.Struct(in); e != nil {
		errs := map[string]string{}
		for _, fe := range e.(validator.ValidationErrors) {
			switch fe.Tag() {
			case "required":
				errs[fe.Field()] = "wajib diisi"
			case "email":
				errs[fe.Field()] = "format email tidak valid"
			case "min":
				errs[fe.Field()] = "minimal " + fe.Param()
			case "max":
				errs[fe.Field()] = "maksimal " + fe.Param()
			case "gte":
				errs[fe.Field()] = "minimal bernilai " + fe.Param()
			case "gt":
				errs[fe.Field()] = "harus lebih dari " + fe.Param()
			case "oneof":
				errs[fe.Field()] = "harus salah satu dari: " + fe.Param()
			default:
				errs[fe.Field()] = "tidak valid"
			}
		}
		return true, response.Invalid(c, errs)
	}
	return false, nil
}

func paging(c fiber.Ctx) (page, limit, offset int) {
	page, _ = strconv.Atoi(c.Query("page", "1"))
	limit, _ = strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return page, limit, (page - 1) * limit
}

func idParam(c fiber.Ctx) (uint, bool) {
	n, err := strconv.ParseUint(c.Params("id"), 10, 64)
	return uint(n), err == nil && n > 0
}
