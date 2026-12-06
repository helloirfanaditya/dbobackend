package auth

import (
	"errors"
	"fmt"
	"time"

	"dbobackend/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const tokenIssuer = "dbo"

type tokenClaims struct {
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

type issuedToken struct {
	Value     string
	SessionID uuid.UUID
	ExpiresAt time.Time
}

type tokenManager struct {
	signatureKey []byte
	accessTTL    time.Duration
	refreshTTL   time.Duration
}

func newTokenManager(cfg config.JWTConfig) *tokenManager {
	return &tokenManager{
		signatureKey: []byte(cfg.SignatureKey),
		accessTTL:    cfg.AccessExpires,
		refreshTTL:   cfg.RefreshExpires,
	}
}

func (m *tokenManager) issue(userID uuid.UUID, tokenType string, ttl time.Duration, now time.Time) (*issuedToken, error) {
	sessionID := uuid.New()
	expiresAt := now.Add(ttl)
	claims := tokenClaims{
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID.String(),
			ID:        sessionID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	value, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.signatureKey)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}
	return &issuedToken{Value: value, SessionID: sessionID, ExpiresAt: expiresAt}, nil
}

func (m *tokenManager) IssueAccess(userID uuid.UUID, now time.Time) (*issuedToken, error) {
	return m.issue(userID, "access", m.accessTTL, now)
}

func (m *tokenManager) IssueRefresh(userID uuid.UUID, now time.Time) (*issuedToken, error) {
	return m.issue(userID, "refresh", m.refreshTTL, now)
}

func (m *tokenManager) parse(value, expectedType string) (uuid.UUID, uuid.UUID, error) {
	claims := &tokenClaims{}
	token, err := jwt.ParseWithClaims(
		value,
		claims,
		func(token *jwt.Token) (any, error) {
			return m.signatureKey, nil
		},
		jwt.WithIssuer(tokenIssuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid || claims.TokenType != expectedType {
		return uuid.Nil, uuid.Nil, errors.New("invalid token")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, uuid.Nil, errors.New("invalid token subject")
	}
	tokenID, err := uuid.Parse(claims.ID)
	if err != nil {
		return uuid.Nil, uuid.Nil, errors.New("invalid token id")
	}
	return userID, tokenID, nil
}

func (m *tokenManager) ParseAccess(value string) (uuid.UUID, uuid.UUID, error) {
	return m.parse(value, "access")
}

func (m *tokenManager) ParseRefresh(value string) (uuid.UUID, uuid.UUID, error) {
	return m.parse(value, "refresh")
}
