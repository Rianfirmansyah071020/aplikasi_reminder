package middleware

import (
	"errors"
	"log"

	"manajemen_message/helper"

	"github.com/gofiber/fiber/v2"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Terjadi kesalahan pada server. Silakan coba lagi."

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code = fiberErr.Code
		message = fiberErr.Message
	} else if err != nil {
		log.Printf("request_id=%v method=%s path=%s error=%v", c.Locals("requestid"), c.Method(), c.Path(), err)
	}

	return helper.Error(c, code, message)
}
