package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"dbobackend/internal/config"
	authDTO "dbobackend/internal/dto/auth"
	"dbobackend/internal/model"
	"dbobackend/internal/repository/auth"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const profileCacheTTL = 15 * time.Minute

type AuthService interface {
	Register(ctx context.Context, req authDTO.RegisterRequest) error
	Login(ctx context.Context, req authDTO.LoginRequest) (*authDTO.LoginResponse, error)
	Refresh(ctx context.Context, req authDTO.RefreshRequest) (*authDTO.LoginResponse, error)
	Profile(ctx context.Context, userID uuid.UUID) (*authDTO.ProfileResponse, error)
	Authenticate(ctx context.Context, accessToken string) (authDTO.AuthContext, error)
}

type authService struct {
	users     auth.AuthRepository
	sessions  auth.SessionRepository
	profiles  auth.ProfileCache
	tokens    *tokenManager
	accessTTL time.Duration
	now       func() time.Time
}

func NewAuthService(
	users auth.AuthRepository,
	sessions auth.SessionRepository,
	profiles auth.ProfileCache,
	jwtCfg config.JWTConfig,
) AuthService {
	return &authService{
		users:     users,
		sessions:  sessions,
		profiles:  profiles,
		tokens:    newTokenManager(jwtCfg),
		accessTTL: jwtCfg.AccessExpires,
		now:       time.Now,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *authService) Register(ctx context.Context, req authDTO.RegisterRequest) error {
	email := normalizeEmail(req.Email)

	exists, err := s.users.ExistsByEmailOrUsername(ctx, email, req.Username)
	if err != nil {
		return err
	}
	if exists {
		return ErrAccountAlreadyRegistered
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return s.users.Create(ctx, &model.User{
		Username: req.Username,
		Email:    email,
		Password: string(hashed),
		Role:     model.UserRoleMerchant,
	})
}

func (s *authService) Login(ctx context.Context, req authDTO.LoginRequest) (*authDTO.LoginResponse, error) {
	user, err := s.users.FindByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	resp, err := s.issueTokens(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	_ = s.profiles.Delete(ctx, user.ID)
	return resp, nil
}

func (s *authService) Refresh(ctx context.Context, req authDTO.RefreshRequest) (*authDTO.LoginResponse, error) {
	userID, oldSessionID, err := s.tokens.ParseRefresh(req.RefreshToken)
	if err != nil {
		return nil, ErrUnauthorized
	}

	sessionUserID, err := s.sessions.FindUserID(ctx, oldSessionID, "refresh")
	if errors.Is(err, auth.ErrSessionNotFound) || sessionUserID != userID {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, fmt.Errorf("find refresh session: %w", err)
	}

	// Rotate: the used refresh token can never be used again.
	if err := s.sessions.Delete(ctx, oldSessionID, "refresh"); err != nil {
		return nil, fmt.Errorf("rotate refresh session: %w", err)
	}

	return s.issueTokens(ctx, userID)
}

func (s *authService) Authenticate(ctx context.Context, accessToken string) (authDTO.AuthContext, error) {
	userID, sessionID, err := s.tokens.ParseAccess(accessToken)
	if err != nil {
		return authDTO.AuthContext{}, ErrUnauthorized
	}

	sessionUserID, err := s.sessions.FindUserID(ctx, sessionID, "access")
	if errors.Is(err, auth.ErrSessionNotFound) || sessionUserID != userID {
		return authDTO.AuthContext{}, ErrUnauthorized
	}
	if err != nil {
		return authDTO.AuthContext{}, fmt.Errorf("find auth session: %w", err)
	}

	profile, err := s.Profile(ctx, userID)
	if err != nil {
		return authDTO.AuthContext{}, err
	}

	return authDTO.AuthContext{
		SessionID: sessionID,
		User: authDTO.AuthUser{
			ID:        profile.ID,
			Email:     profile.Email,
			Username:  profile.Username,
			Role:      profile.Role,
			CreatedAt: profile.CreatedAt,
			UpdatedAt: profile.UpdatedAt,
		},
	}, nil
}

func (s *authService) Profile(ctx context.Context, userID uuid.UUID) (*authDTO.ProfileResponse, error) {
	// Cache errors are treated as a miss, so Redis trouble never blocks the request.
	if cached, err := s.profiles.Get(ctx, userID); err == nil && cached != nil {
		return cached, nil
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	if user == nil {
		return nil, ErrUnauthorized
	}

	profile := authDTO.NewProfileResponse(user)
	_ = s.profiles.Set(ctx, userID, &profile, profileCacheTTL)
	return &profile, nil
}

// issueTokens creates an access/refresh pair and stores both sessions in Redis.
func (s *authService) issueTokens(ctx context.Context, userID uuid.UUID) (*authDTO.LoginResponse, error) {
	now := s.now()

	access, err := s.tokens.IssueAccess(userID, now)
	if err != nil {
		return nil, err
	}
	refresh, err := s.tokens.IssueRefresh(userID, now)
	if err != nil {
		return nil, err
	}

	if err := s.sessions.Create(ctx, access.SessionID, userID, "access", access.ExpiresAt.Sub(now)); err != nil {
		return nil, fmt.Errorf("create access session: %w", err)
	}
	if err := s.sessions.Create(ctx, refresh.SessionID, userID, "refresh", refresh.ExpiresAt.Sub(now)); err != nil {
		return nil, fmt.Errorf("create refresh session: %w", err)
	}

	return &authDTO.LoginResponse{
		AccessToken:  access.Value,
		RefreshToken: refresh.Value,
		ExpiredIn:    int64(s.accessTTL.Seconds()),
	}, nil
}
