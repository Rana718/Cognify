package response

import (
	"github.com/gofiber/fiber/v3"
)

type Envelope struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	Success    bool   `json:"success"`
}

func Success(c fiber.Ctx, message string, data any, status ...int) error {
	code := fiber.StatusOK
	if len(status) > 0 && status[0] != 0 {
		code = status[0]
	}
	return c.Status(code).JSON(Envelope{
		StatusCode: code,
		Message:    message,
		Data:       data,
		Success:    true,
	})
}

func Created(c fiber.Ctx, message string, data any) error {
	return Success(c, message, data, fiber.StatusCreated)
}

func Error(c fiber.Ctx, message string, status ...int) error {
	code := fiber.StatusInternalServerError
	if len(status) > 0 && status[0] != 0 {
		code = status[0]
	}
	return c.Status(code).JSON(Envelope{
		StatusCode: code,
		Message:    message,
		Data:       nil,
		Success:    false,
	})
}

func ErrorWithData(c fiber.Ctx, message string, status int, data any) error {
	return c.Status(status).JSON(Envelope{
		StatusCode: status,
		Message:    message,
		Data:       data,
		Success:    false,
	})
}
