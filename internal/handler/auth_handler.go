package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ingfosbreak/go-auth/internal/service"
)

type AuthHandler struct {
	service service.UserService
}

func NewAuthHandler(s service.UserService) *AuthHandler {
	return &AuthHandler{service: s}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	data := struct {
		Email 	 string `json:"email"`
		Password string `json:"password"`
	}{}

	if err := c.BodyParser(&data); err != nil {
		return fiber.ErrBadRequest
	}

	err := h.service.Register(c.Context(), data.Email, data.Password)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	data := struct {
		Email 	 string `json:"email"`
		Password string `json:"password"`
	}{}

	if err := c.BodyParser(&data); err != nil {
		return fiber.ErrBadRequest
	}

	user, err := h.service.Login(c.Context(), data.Email, data.Password)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	return c.JSON(user)
}