package controller

import (
	"manajemen_message/config"
	"manajemen_message/dto"
	"manajemen_message/helper"
	"manajemen_message/middleware"
	"manajemen_message/service"
	"manajemen_message/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(s *service.AuthService) *AuthController {
	return &AuthController{s}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthController) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Error(c, fiber.StatusBadRequest, "Request login tidak valid")
	}

	data, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		// Pesan publik dibuat generik agar tidak membuka informasi username yang valid.
		return helper.Error(c, fiber.StatusUnauthorized, "Username atau password salah")
	}

	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    data.Token,
		Domain:   ".lightmindcreative.my.id",
		Path:     "/",
		HTTPOnly: true,
		Secure:   config.CookieSecure(),
		SameSite: config.CookieSameSite(),
		MaxAge:   int(utils.TokenExpiryDuration().Seconds()),
	})
	data.Token = ""

	return helper.Success(c, fiber.StatusOK, "Login berhasil", data)
}

func (h *AuthController) Session(c *fiber.Ctx) error {
	claims, ok := c.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid")
	}
	data, err := h.authService.Session(claims.UserID, claims.Level, claims.InstansiID)
	if err != nil {
		return helper.Error(c, fiber.StatusUnauthorized, err.Error())
	}
	return helper.Success(c, fiber.StatusOK, "Sesi aktif", data)
}

func (h *AuthController) UpdateProfile(c *fiber.Ctx) error {
	claims, ok := c.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid")
	}
	req, ok := c.Locals(middleware.BodyKey).(dto.UpdateProfileRequest)
	if !ok {
		return helper.Error(c, fiber.StatusBadRequest, "Request profil tidak valid")
	}
	data, err := h.authService.UpdateProfile(claims.UserID, claims.Level, claims.InstansiID, req)
	if err != nil {
		return helper.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return helper.Success(c, fiber.StatusOK, "Profil berhasil diperbarui", data)
}

func (h *AuthController) ChangePassword(c *fiber.Ctx) error {
	claims, ok := c.Locals("user").(*utils.Claims)
	if !ok || claims == nil {
		return helper.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid")
	}
	req, ok := c.Locals(middleware.BodyKey).(dto.ChangePasswordRequest)
	if !ok {
		return helper.Error(c, fiber.StatusBadRequest, "Request password tidak valid")
	}
	if err := h.authService.ChangePassword(claims.UserID, claims.Level, claims.InstansiID, req); err != nil {
		return helper.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return helper.Success(c, fiber.StatusOK, "Password berhasil diperbarui", fiber.Map{"updated": true})
}

func (h *AuthController) Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Domain:   ".lightmindcreative.my.id",
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   config.CookieSecure(),
		SameSite: config.CookieSameSite(),
		MaxAge:   -1,
	})
	// Bersihkan cookie legacy yang dulu dibuat dari JavaScript.
	for _, name := range []string{"user", "petugas", "instansi"} {
		c.Cookie(&fiber.Cookie{Name: strings.TrimSpace(name), Value: "", Domain: ".lightmindcreative.my.id", Path: "/", MaxAge: -1})
	}
	return helper.Success(c, fiber.StatusOK, "Logout berhasil", fiber.Map{"logged_out": true})
}
