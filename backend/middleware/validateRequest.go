package middleware

import (
	"fmt"
	"manajemen_message/helper"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New()

func init() {
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			return field.Name
		}
		name := strings.Split(jsonTag, ",")[0]
		if name == "" {
			return field.Name
		}
		return name
	})
}

const BodyKey = "validatedBody"

func ValidateRequest[T any]() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body T

		if err := c.BodyParser(&body); err != nil {
			return helper.ErrorWithDetails(c, fiber.StatusBadRequest, "Body request tidak valid. Pastikan format JSON benar.", fiber.Map{
				"reason": err.Error(),
			})
		}

		if err := validate.Struct(body); err != nil {
			fieldErrors := make([]helper.FieldError, 0)
			if validationErrors, ok := err.(validator.ValidationErrors); ok {
				for _, e := range validationErrors {
					fieldErrors = append(fieldErrors, helper.FieldError{
						Field:   e.Field(),
						Rule:    e.Tag(),
						Message: validationMessage(e),
					})
				}
			} else {
				fieldErrors = append(fieldErrors, helper.FieldError{Field: "body", Message: err.Error()})
			}
			return helper.ValidationError(c, fieldErrors)
		}

		c.Locals(BodyKey, body)
		return c.Next()
	}
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s wajib diisi", e.Field())
	case "email":
		return fmt.Sprintf("%s harus berupa email valid", e.Field())
	case "min":
		return fmt.Sprintf("%s minimal %s karakter/nilai", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%s maksimal %s karakter/nilai", e.Field(), e.Param())
	case "oneof":
		return fmt.Sprintf("%s hanya boleh berisi salah satu dari: %s", e.Field(), e.Param())
	case "gte":
		return fmt.Sprintf("%s harus lebih besar atau sama dengan %s", e.Field(), e.Param())
	case "gt":
		return fmt.Sprintf("%s harus lebih besar dari %s", e.Field(), e.Param())
	default:
		return fmt.Sprintf("%s tidak valid (%s)", e.Field(), e.Tag())
	}
}
