package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/valium69mg/auth-service/repository"
	"github.com/valium69mg/auth-service/utils"
)

type RefreshTokenService struct {
	repo              *repository.RefreshTokenRepository
	expirationMinutes int
}

func NewRefreshTokenService(repo *repository.RefreshTokenRepository, expirationMinutes int) *RefreshTokenService {
	return &RefreshTokenService{repo: repo, expirationMinutes: expirationMinutes}
}

func (s *RefreshTokenService) GetNewTokenForAuth(ctx context.Context, userId uuid.UUID) (string, error) {
	err := s.RevokePreviousRefreshTokens(ctx, userId)
	if err != nil {
		return "", err
	}
	newRefreshToken, err := s.CreateNewRefreshToken(ctx, userId)
	if err != nil {
		return "", err
	}
	return newRefreshToken, nil
}
func (s *RefreshTokenService) CreateNewRefreshToken(ctx context.Context, userId uuid.UUID) (string, error) {
	rt, err := s.createRefreshTokenEntity(userId)
	if err != nil {
		return "", err
	}
	err = s.repo.CreateRefreshToken(ctx, rt)
	if err != nil {
		return "", err
	}
	return rt.TokenHash, nil
}

func (s *RefreshTokenService) RevokePreviousRefreshTokens(ctx context.Context, userId uuid.UUID) error {
	err := s.repo.RevokeAllRefreshTokens(ctx, userId)
	return err
}

func (s *RefreshTokenService) createRefreshTokenEntity(userId uuid.UUID) (*repository.RefreshToken, error) {
	tokenHash, err := utils.RandomHash()
	if err != nil {
		return nil, err
	}
	expiresAt := s.getExpiresAt()
	return &repository.RefreshToken{ID: uuid.New(), UserID: userId, TokenHash: tokenHash, ExpiresAt: expiresAt, Revoked: false,
		CreatedAt: time.Now()}, nil
}

func (s *RefreshTokenService) getExpiresAt() time.Time {
	return time.Now().Add(time.Minute * time.Duration(s.expirationMinutes))
}

func (s *RefreshTokenService) ValidateRefreshToken(ctx context.Context, token string) (uuid.UUID, error) {
	rt, err := s.repo.GetByTokenHash(ctx, token)
	if err != nil {
		return uuid.Nil, err
	}

	if rt.Revoked {
		return uuid.Nil, errors.New("Token revoked")
	}

	if time.Now().After(rt.ExpiresAt) {
		return uuid.Nil, errors.New("Token expired")
	}

	return rt.UserID, nil
}
