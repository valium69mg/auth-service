package service

import (
	"context"

	"github.com/google/uuid"
)

type AuthService struct {
	jwtService          *JwtService
	refreshTokenService *RefreshTokenService
	userService         *UserService
}

type LoginDTO struct {
	JwtToken     string `json:"jwtToken"`
	RefreshToken string `json:"refreshToken"`
}

func NewAuthService(
	jwtService *JwtService,
	refreshTokenService *RefreshTokenService,
	userService *UserService,
) *AuthService {
	return &AuthService{
		jwtService:          jwtService,
		refreshTokenService: refreshTokenService,
		userService:         userService,
	}
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (LoginDTO, error) {
	user, err := s.userService.ValidateCredentials(ctx, email, password)
	if err != nil {
		return LoginDTO{}, err
	}
	rt, err := s.refreshTokenService.GetNewTokenForAuth(ctx, user.ID)
	if err != nil {
		return LoginDTO{}, err
	}
	jwt, err := s.jwtService.IssueToken(user.ID)
	if err != nil {
		return LoginDTO{}, err
	}
	return LoginDTO{JwtToken: jwt, RefreshToken: rt}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, tokenHash string) (LoginDTO, error) {
	userId, err := s.refreshTokenService.ValidateRefreshToken(ctx, tokenHash)
	if err != nil {
		return LoginDTO{}, err
	}
	rt, err := s.refreshTokenService.GetNewTokenForAuth(ctx, userId)
	if err != nil {
		return LoginDTO{}, err
	}
	jwt, err := s.jwtService.IssueToken(userId)
	if err != nil {
		return LoginDTO{}, err
	}
	return LoginDTO{JwtToken: jwt, RefreshToken: rt}, nil
}

func (s *AuthService) Logout(ctx context.Context, userId uuid.UUID) error {
	err := s.refreshTokenService.RevokePreviousRefreshTokens(ctx, userId)
	if err != nil {
		return err
	}
	return nil
}
