// Package service holds the application's business logic.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aircase/auth-service/internal/authclaims"
	"github.com/aircase/auth-service/internal/config"
	"github.com/aircase/auth-service/internal/model"
	"github.com/aircase/auth-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ErrEmailTaken is returned when registering an already-used email.
var ErrEmailTaken = errors.New("email already in use")

// ErrInvalidCredentials is returned for any failed login. It is intentionally
// generic so callers cannot tell whether the email or the password was wrong.
var ErrInvalidCredentials = errors.New("invalid credentials")

// userRepo is the subset of the repository the service depends on.
type userRepo interface {
	Create(ctx context.Context, u *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
}

// AuthService handles registration, login, and token issuance.
type AuthService struct {
	repo      userRepo
	jwtSecret []byte
	jwtTTL    time.Duration
}

// NewAuthService builds an AuthService.
func NewAuthService(repo userRepo, cfg *config.Config) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: []byte(cfg.JWTSecret),
		jwtTTL:    cfg.JWTTTL,
	}
}

// Register hashes the password and persists a new user.
func (s *AuthService) Register(ctx context.Context, email, password string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("service: hash password: %w", err)
	}

	u := &model.User{
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return u, nil
}

// Login verifies credentials and returns a signed JWT on success.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.issueToken(u)
}

func (s *AuthService) issueToken(u *model.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": u.ID.Hex(),
		"iat":     now.Unix(),
		"exp":     now.Add(s.jwtTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("service: sign token: %w", err)
	}
	return signed, nil
}

// Introspect validates a JWT and reports whether it is active along with its
// identity claims. It is the server side of the token-introspection contract
// that api-service relies on (RFC 7662-style): the signing secret never leaves
// this service. A missing, malformed, badly-signed, or expired token yields an
// inactive response rather than an error — callers treat "not active" as
// "unauthorized".
func (s *AuthService) Introspect(tokenStr string) authclaims.IntrospectResponse {
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return authclaims.IntrospectResponse{Active: false}
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return authclaims.IntrospectResponse{Active: false}
	}
	uid, _ := claims["user_id"].(string)
	if uid == "" {
		return authclaims.IntrospectResponse{Active: false}
	}

	resp := authclaims.IntrospectResponse{Active: true, UserID: uid}
	if exp, ok := claims["exp"].(float64); ok {
		resp.Exp = int64(exp)
	}
	return resp
}
