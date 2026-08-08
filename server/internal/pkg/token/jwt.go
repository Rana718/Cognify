package token

import (
	"errors"
	"time"

	"live_server/internal/pkg/apperr"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Claims struct {
	UserID   string `json:"sub"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Verified bool   `json:"isVerified"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret []byte
	expiry time.Duration
}

func NewManager(secret string, expiry time.Duration) *Manager {
	return &Manager{secret: []byte(secret), expiry: expiry}
}

type Identity struct {
	ID       bson.ObjectID
	Username string
	Email    string
	Verified bool
}

func (m *Manager) Sign(id Identity, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(m.expiry)
	claims := Claims{
		UserID:   id.ID.Hex(),
		Username: id.Username,
		Email:    id.Email,
		Verified: id.Verified,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   id.ID.Hex(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, apperr.Internal(err, "Failed to sign session token")
	}
	return signed, expiresAt, nil
}

func (m *Manager) Verify(raw string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		return nil, apperr.Unauthorized("Invalid or expired session")
	}
	if claims.UserID == "" {
		return nil, apperr.Unauthorized("Invalid session payload")
	}
	return claims, nil
}

func (m *Manager) Expiry() time.Duration {
	return m.expiry
}
