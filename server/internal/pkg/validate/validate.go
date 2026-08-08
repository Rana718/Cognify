package validate

import (
	"regexp"
	"strings"

	"live_server/internal/pkg/apperr"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	emailPattern    = regexp.MustCompile(`^[a-zA-Z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+(?:\.[a-zA-Z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+)*@(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`)
)

func Username(value string) error {
	trimmed := strings.TrimSpace(value)
	switch {
	case len(trimmed) < 2:
		return apperr.BadRequest("Username must be at least 2 characters long")
	case len(trimmed) > 20:
		return apperr.BadRequest("Username must be at most 20 characters long")
	case !usernamePattern.MatchString(trimmed):
		return apperr.BadRequest("Username must not contain special characters")
	}
	return nil
}

func Email(value string) error {
	if !emailPattern.MatchString(strings.TrimSpace(value)) {
		return apperr.BadRequest("Invalid email address")
	}
	return nil
}

func SignUpPassword(value string) error {
	if len(value) < 6 {
		return apperr.BadRequest("Password must be at least 6 characters long")
	}
	return nil
}

func ResetPassword(value string) error {
	if len(value) < 10 {
		return apperr.BadRequest("Password must be atleast of 10 characters.")
	}
	return nil
}

func VerifyCode(value string) error {
	if len(strings.TrimSpace(value)) != 6 {
		return apperr.BadRequest("Verification code must be of 6 digits")
	}
	return nil
}

func Required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return apperr.BadRequest(field + " is required")
	}
	return nil
}
