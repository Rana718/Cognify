package handler

import (
	"time"

	"live_server/internal/config"
	"live_server/internal/dto"
	"live_server/internal/middleware"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
)

type AuthHandler struct {
	auth *service.AuthService
	cfg  *config.Config
}

func NewAuthHandler(auth *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{auth: auth, cfg: cfg}
}

func (h *AuthHandler) SignUp(c fiber.Ctx) error {
	var body dto.SignUpRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Missing required fields")
	}
	if body.Username == "" || body.Email == "" || body.Password == "" {
		return apperr.BadRequest("Missing required fields")
	}
	if err := h.auth.Register(c.Context(), body.Username, body.Email, body.Password); err != nil {
		return err
	}
	return response.Success(c, "Verification code sent to email", nil)
}

func (h *AuthHandler) VerifyCode(c fiber.Ctx) error {
	var body dto.VerifyCodeRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	if err := h.auth.VerifyCode(c.Context(), body.Username, body.Code); err != nil {
		return err
	}
	return response.Success(c, "User registered successfully, please login to continue", nil)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var body dto.LoginRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}

	session, err := h.auth.Login(c.Context(), body.Identifier, body.Password)
	if err != nil {
		return err
	}

	h.setCookie(c, session.Token, session.ExpiresAt)
	return response.Success(c, "Signed in successfully", session)
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	h.clearCookie(c)
	return response.Success(c, "Signed out successfully", nil)
}

func (h *AuthHandler) Session(c fiber.Ctx) error {
	userID := middleware.UserID(c)
	if userID == "" {
		return response.Success(c, "No active session", nil)
	}

	user, err := h.auth.Current(c.Context(), userID)
	if err != nil {
		if apperr.IsNotFound(err) {
			return response.Success(c, "No active session", nil)
		}
		return err
	}
	return response.Success(c, "Session", fiber.Map{"user": user})
}

func (h *AuthHandler) CheckUsername(c fiber.Ctx) error {
	username := c.Query("username")
	if err := h.auth.UsernameAvailable(c.Context(), username); err != nil {
		return err
	}
	return response.Success(c, "Username is unique", nil)
}

func (h *AuthHandler) ForgotPassword(c fiber.Ctx) error {
	var body dto.ForgotPasswordRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	if err := h.auth.RequestPasswordReset(c.Context(), body.Email); err != nil {
		return err
	}
	return response.Success(c, "Password reset email sent", nil)
}

func (h *AuthHandler) ResetPassword(c fiber.Ctx) error {
	var body dto.ResetPasswordRequest
	if err := c.Bind().JSON(&body); err != nil {
		return apperr.BadRequest("Invalid request body")
	}
	if err := h.auth.ResetPassword(c.Context(), body.Token, body.UserID, body.Password); err != nil {
		return err
	}
	return response.Success(c, "Successfully updated password", nil)
}

func (h *AuthHandler) setCookie(c fiber.Ctx, value string, expires time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.CookieName,
		Value:    value,
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		Expires:  expires,
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

func (h *AuthHandler) clearCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.CookieName,
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}
