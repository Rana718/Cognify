package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"live_server/internal/config"
	"live_server/internal/model"
	"live_server/internal/pkg/apperr"
	"live_server/internal/pkg/hash"
	"live_server/internal/pkg/mailer"
	"live_server/internal/pkg/token"
	"live_server/internal/pkg/validate"
	"live_server/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	verifyCodeTTL   = 10 * time.Minute
	resetTokenTTL   = 15 * time.Minute
	resetTokenCost  = 12
	verifyCodeChars = 6
)

type AuthService struct {
	users      *repository.UserRepository
	unverified *repository.UnverifiedUserRepository
	resets     *repository.PasswordResetRepository
	tokens     *token.Manager
	mail       *mailer.Mailer
	cfg        *config.Config
}

func NewAuthService(
	users *repository.UserRepository,
	unverified *repository.UnverifiedUserRepository,
	resets *repository.PasswordResetRepository,
	tokens *token.Manager,
	mail *mailer.Mailer,
	cfg *config.Config,
) *AuthService {
	return &AuthService{users: users, unverified: unverified, resets: resets, tokens: tokens, mail: mail, cfg: cfg}
}

type Session struct {
	Token     string      `json:"-"`
	ExpiresAt time.Time   `json:"expiresAt"`
	User      *model.User `json:"user"`
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) error {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	if err := validate.Username(username); err != nil {
		return err
	}
	if err := validate.Email(email); err != nil {
		return err
	}
	if err := validate.SignUpPassword(password); err != nil {
		return err
	}

	taken, err := s.users.VerifiedUsernameExists(ctx, username)
	if err != nil {
		return err
	}
	if taken {
		return apperr.BadRequest("Username already exists")
	}

	if existing, err := s.users.ByEmail(ctx, email); err != nil {
		return err
	} else if existing != nil {
		return apperr.BadRequest("An account with this email already exists")
	}

	code, err := hash.NumericCode(verifyCodeChars)
	if err != nil {
		return apperr.Internal(err, "Error in registering the user")
	}
	digest, err := hash.Password(password)
	if err != nil {
		return apperr.Internal(err, "Error in registering the user")
	}

	now := time.Now().UTC()
	if _, err := s.unverified.Upsert(ctx,
		bson.M{"email": email},
		bson.M{"$set": bson.M{
			"username":         username,
			"email":            email,
			"password":         digest,
			"verifyCode":       code,
			"verifyCodeExpiry": now.Add(verifyCodeTTL),
			"createdAt":        now,
		}},
	); err != nil {
		return err
	}

	if err := s.mail.SendVerification(email, username, code); err != nil {
		if !s.cfg.IsProduction() {
			slog.Warn("verification email delivery failed; use development verification code",
				slog.String("email", email),
				slog.String("verificationCode", code),
				slog.String("error", err.Error()),
			)
			return nil
		}
		_, _ = s.unverified.DeleteMany(ctx, bson.M{"email": email})
		return apperr.Internal(err, "Account not created. Failed to receive verification code from email")
	}
	return nil
}

func (s *AuthService) VerifyCode(ctx context.Context, username, code string) error {
	if err := validate.VerifyCode(code); err != nil {
		return err
	}

	pending, err := s.unverified.ByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return err
	}
	if pending == nil {
		return apperr.BadRequest("Verification session expired or invalid.")
	}
	if pending.VerifyCode != code {
		return apperr.BadRequest("Invalid verification code.")
	}
	if !pending.VerifyCodeExpiry.IsZero() && time.Now().UTC().After(pending.VerifyCodeExpiry) {
		return apperr.BadRequest("Verification session expired or invalid.")
	}

	now := time.Now().UTC()
	expiry := now.Add(time.Hour)
	user := &model.User{
		Username:         pending.Username,
		Email:            pending.Email,
		Password:         pending.Password,
		IsVerified:       true,
		VerifyCode:       pending.VerifyCode,
		VerifyCodeExpiry: &expiry,
		AvatarType:       model.AvatarInitial,
		AvatarInitials:   Initials(pending.Username),
		Workspace:        []bson.ObjectID{},
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if _, err := s.users.Insert(ctx, user); err != nil {
		return err
	}
	_, _ = s.unverified.DeleteMany(ctx, bson.M{"email": pending.Email})
	return nil
}

func (s *AuthService) Login(ctx context.Context, identifier, password string) (*Session, error) {
	user, err := s.users.ByIdentifier(ctx, strings.TrimSpace(identifier))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperr.Unauthorized("No user found with this email.")
	}
	if !user.IsVerified {
		return nil, apperr.Unauthorized("Please verify your account before login.")
	}
	if !hash.ComparePassword(user.Password, password) {
		return nil, apperr.Unauthorized("Incorrect Password")
	}
	return s.issue(user)
}

func (s *AuthService) UsernameAvailable(ctx context.Context, username string) error {
	if err := validate.Username(username); err != nil {
		return err
	}
	taken, err := s.users.VerifiedUsernameExists(ctx, strings.TrimSpace(username))
	if err != nil {
		return err
	}
	if taken {
		return apperr.BadRequest("Username already exist")
	}
	return nil
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.users.ByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return err
	}
	if user == nil {
		return apperr.New(405, "User does not exist. Please sign up")
	}

	if _, err := s.resets.DeleteMany(ctx, bson.M{"userId": user.ID}); err != nil {
		return err
	}

	raw, err := hash.RandomHex(32)
	if err != nil {
		return apperr.Internal(err, "Failed to send password reset email")
	}
	digest, err := hash.Token(raw, resetTokenCost)
	if err != nil {
		return apperr.Internal(err, "Failed to send password reset email")
	}

	if _, err := s.resets.Insert(ctx, &model.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: digest,
		ExpiresAt: time.Now().UTC().Add(resetTokenTTL),
	}); err != nil {
		return err
	}

	link := s.cfg.AppURL + "/reset-password?token=" + raw + "&id=" + user.ID.Hex()
	if err := s.mail.SendPasswordReset(user.Username, user.Email, link); err != nil {
		return apperr.Internal(err, "Failed to send password reset email")
	}
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, rawToken, userID, password string) error {
	if err := validate.ResetPassword(password); err != nil {
		return err
	}

	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return apperr.BadRequest("Token is invalid.")
	}

	record, err := s.resets.ByUser(ctx, uid)
	if err != nil {
		return err
	}
	if record == nil || record.ExpiresAt.Before(time.Now().UTC()) {
		return apperr.BadRequest("Token is invalid or has expired")
	}
	if !hash.CompareToken(record.TokenHash, rawToken) {
		return apperr.BadRequest("Token is invalid.")
	}

	digest, err := hash.Password(password)
	if err != nil {
		return apperr.Internal(err, "Failed to update password. Please try again")
	}
	if err := s.users.UpdateByID(ctx, uid, bson.M{"$set": bson.M{"password": digest}}); err != nil {
		return err
	}
	return s.resets.DeleteByID(ctx, record.ID)
}

func (s *AuthService) OAuthUpsert(ctx context.Context, email, name, avatarURL string) (*Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, apperr.BadRequest("Email is required")
	}

	user, err := s.users.ByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		username := oauthUsername(name, email)
		if existing, err := s.users.ByUsername(ctx, username); err != nil {
			return nil, err
		} else if existing != nil {
			suffix, _ := hash.RandomHex(3)
			username = username + suffix
		}

		password, err := hash.RandomHex(16)
		if err != nil {
			return nil, apperr.Internal(err, "Failed to create account")
		}
		digest, err := hash.Password(password)
		if err != nil {
			return nil, apperr.Internal(err, "Failed to create account")
		}

		display := name
		if display == "" {
			display = username
		}

		now := time.Now().UTC()
		user = &model.User{
			Username:       username,
			Email:          email,
			Password:       digest,
			IsVerified:     true,
			AvatarType:     model.AvatarInitial,
			AvatarInitials: Initials(display),
			Workspace:      []bson.ObjectID{},
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if avatarURL != "" {
			user.AvatarType = model.AvatarImage
			user.AvatarURL = &avatarURL
		}

		id, err := s.users.Insert(ctx, user)
		if err != nil {
			return nil, err
		}
		user.ID = id
	}

	return s.issue(user)
}

func (s *AuthService) Current(ctx context.Context, userID string) (*model.User, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, apperr.Unauthorized("Unauthorized")
	}
	return s.users.FindByID(ctx, id)
}

func (s *AuthService) issue(user *model.User) (*Session, error) {
	signed, expiresAt, err := s.tokens.Sign(token.Identity{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Verified: user.IsVerified,
	}, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return &Session{Token: signed, ExpiresAt: expiresAt, User: user}, nil
}

func Initials(name string) string {
	if strings.TrimSpace(name) == "" {
		return "U"
	}
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) == 1 {
		return strings.ToUpper(parts[0][:1])
	}
	return strings.ToUpper(parts[0][:1] + parts[1][:1])
}

func oauthUsername(name, email string) string {
	base := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))
	if base == "" {
		base, _, _ = strings.Cut(email, "@")
	}
	return base
}
