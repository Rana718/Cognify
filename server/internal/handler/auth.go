package handler

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"live_server/internal/config"
	"live_server/internal/dto"
	"live_server/internal/middleware"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/response"
	"live_server/internal/service"

	"github.com/gofiber/fiber/v3"
)

const oauthStateCookie = "ss_oauth_state"

type oauthProvider struct {
	clientID, clientSecret, authURL, tokenURL, userURL, scope string
}

type oauthState struct {
	Provider string `json:"provider"`
	Nonce    string `json:"nonce"`
	Expires  int64  `json:"expires"`
}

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

func (h *AuthHandler) OAuthStart(c fiber.Ctx) error {
	providerName := strings.ToLower(c.Params("provider"))
	provider, ok := h.oauthProvider(providerName)
	if !ok {
		return apperr.NotFound("OAuth provider not found")
	}
	if provider.clientID == "" || provider.clientSecret == "" {
		return apperr.New(fiber.StatusServiceUnavailable, "OAuth provider is not configured")
	}

	nonceBytes := make([]byte, 32)
	if _, err := rand.Read(nonceBytes); err != nil {
		return apperr.Internal(err, "Failed to start OAuth sign in")
	}
	state, err := h.signOAuthState(oauthState{
		Provider: providerName,
		Nonce:    base64.RawURLEncoding.EncodeToString(nonceBytes),
		Expires:  time.Now().Add(10 * time.Minute).Unix(),
	})
	if err != nil {
		return apperr.Internal(err, "Failed to start OAuth sign in")
	}

	c.Cookie(&fiber.Cookie{
		Name: oauthStateCookie, Value: state, Path: "/api/auth/oauth/",
		MaxAge: 600, HTTPOnly: true, Secure: h.cfg.CookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})

	params := url.Values{
		"client_id":     {provider.clientID},
		"redirect_uri":  {h.oauthCallbackURL(providerName)},
		"response_type": {"code"},
		"scope":         {provider.scope},
		"state":         {state},
	}
	if providerName == "google" {
		params.Set("access_type", "online")
		params.Set("prompt", "select_account")
	}
	return c.Redirect().To(provider.authURL + "?" + params.Encode())
}

func (h *AuthHandler) OAuthCallback(c fiber.Ctx) error {
	providerName := strings.ToLower(c.Params("provider"))
	provider, ok := h.oauthProvider(providerName)
	if !ok {
		return h.oauthFailure(c, "unsupported_provider")
	}
	state := c.Query("state")
	storedState := c.Cookies(oauthStateCookie)
	h.clearOAuthState(c)
	if state == "" || storedState == "" || !h.validOAuthState(state, storedState, providerName) {
		return h.oauthFailure(c, "invalid_state")
	}
	if providerError := c.Query("error"); providerError != "" {
		return h.oauthFailure(c, providerError)
	}
	code := c.Query("code")
	if code == "" {
		return h.oauthFailure(c, "missing_code")
	}

	accessToken, err := h.exchangeOAuthCode(providerName, provider, code)
	if err != nil {
		return h.oauthFailure(c, "token_exchange_failed")
	}
	email, name, avatar, err := h.fetchOAuthProfile(providerName, provider, accessToken)
	if err != nil || email == "" {
		return h.oauthFailure(c, "profile_fetch_failed")
	}
	session, err := h.auth.OAuthUpsert(c.Context(), email, name, avatar)
	if err != nil {
		return h.oauthFailure(c, "account_setup_failed")
	}
	h.setCookie(c, session.Token, session.ExpiresAt)
	return c.Redirect().To(strings.TrimRight(h.cfg.AppURL, "/") + "/dashboard")
}

func (h *AuthHandler) oauthProvider(name string) (oauthProvider, bool) {
	switch name {
	case "google":
		return oauthProvider{h.cfg.GoogleID, h.cfg.GoogleSecret, "https://accounts.google.com/o/oauth2/v2/auth", "https://oauth2.googleapis.com/token", "https://openidconnect.googleapis.com/v1/userinfo", "openid email profile"}, true
	case "github":
		return oauthProvider{h.cfg.GithubID, h.cfg.GithubSecret, "https://github.com/login/oauth/authorize", "https://github.com/login/oauth/access_token", "https://api.github.com/user", "read:user user:email"}, true
	default:
		return oauthProvider{}, false
	}
}

func (h *AuthHandler) oauthCallbackURL(provider string) string {
	return strings.TrimRight(h.cfg.APIURL, "/") + "/api/auth/oauth/" + provider + "/callback"
}

func (h *AuthHandler) signOAuthState(payload oauthState) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, []byte(h.cfg.OAuthStateSecret))
	_, _ = mac.Write([]byte(encoded))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (h *AuthHandler) validOAuthState(state, cookie, provider string) bool {
	if !hmac.Equal([]byte(state), []byte(cookie)) {
		return false
	}
	parts := strings.Split(state, ".")
	if len(parts) != 2 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(h.cfg.OAuthStateSecret))
	_, _ = mac.Write([]byte(parts[0]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var payload oauthState
	return json.Unmarshal(raw, &payload) == nil && payload.Provider == provider && payload.Nonce != "" && payload.Expires >= time.Now().Unix()
}

func (h *AuthHandler) exchangeOAuthCode(name string, provider oauthProvider, code string) (string, error) {
	form := url.Values{"client_id": {provider.clientID}, "client_secret": {provider.clientSecret}, "code": {code}, "redirect_uri": {h.oauthCallbackURL(name)}}
	if name == "google" {
		form.Set("grant_type", "authorization_code")
	}
	req, err := http.NewRequest(http.MethodPost, provider.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("oauth token endpoint returned %d", resp.StatusCode)
	}
	var body struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if body.AccessToken == "" {
		return "", fmt.Errorf("oauth token missing: %s", body.Error)
	}
	return body.AccessToken, nil
}

func (h *AuthHandler) fetchOAuthProfile(name string, provider oauthProvider, accessToken string) (string, string, string, error) {
	req, _ := http.NewRequest(http.MethodGet, provider.userURL, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "StudySprout")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", "", fmt.Errorf("oauth profile endpoint returned %d", resp.StatusCode)
	}
	var profile struct {
		Email     string `json:"email"`
		Name      string `json:"name"`
		Picture   string `json:"picture"`
		AvatarURL string `json:"avatar_url"`
		Login     string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return "", "", "", err
	}
	if name == "google" {
		return profile.Email, profile.Name, profile.Picture, nil
	}
	if profile.Email == "" {
		email, err := h.fetchGitHubEmail(accessToken)
		if err != nil {
			return "", "", "", err
		}
		profile.Email = email
	}
	if profile.Name == "" {
		profile.Name = profile.Login
	}
	return profile.Email, profile.Name, profile.AvatarURL, nil
}

func (h *AuthHandler) fetchGitHubEmail(accessToken string) (string, error) {
	req, _ := http.NewRequest(http.MethodGet, "https://api.github.com/user/emails", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "StudySprout")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("github email endpoint returned %d", resp.StatusCode)
	}
	var emails []struct {
		Email             string `json:"email"`
		Primary, Verified bool
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}
	for _, item := range emails {
		if item.Primary && item.Verified {
			return item.Email, nil
		}
	}
	for _, item := range emails {
		if item.Verified {
			return item.Email, nil
		}
	}
	return "", fmt.Errorf("github account has no verified email")
}

func (h *AuthHandler) oauthFailure(c fiber.Ctx, code string) error {
	target := strings.TrimRight(h.cfg.AppURL, "/") + "/sign-in?oauth_error=" + url.QueryEscape(code)
	return c.Redirect().To(target)
}

func (h *AuthHandler) clearOAuthState(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{Name: oauthStateCookie, Value: "", Path: "/api/auth/oauth/", Expires: time.Now().Add(-time.Hour), HTTPOnly: true, Secure: h.cfg.CookieSecure, SameSite: fiber.CookieSameSiteLaxMode})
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
