package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JwtService struct {
	secret            []byte
	expirationMinutes int
	issuer            string
}
type JwtClaims struct {
	UserID uuid.UUID `json:"userId"`
	jwt.RegisteredClaims
}

func NewJwtService(secret string, expirationMinutes int, issuer string) *JwtService {
	return &JwtService{
		secret:            []byte(secret),
		expirationMinutes: expirationMinutes,
		issuer:            issuer,
	}
}

func (s *JwtService) IssueToken(userId uuid.UUID) (string, error) {
	now := time.Now()

	claims := JwtClaims{
		UserID: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:  userId.String(),
			Issuer:   s.issuer,
			IssuedAt: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(
				now.Add(time.Minute * time.Duration(s.expirationMinutes)),
			),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.secret)
}

func (s *JwtService) ValidateToken(tokenString string) (*JwtClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JwtClaims{},
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return s.secret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JwtClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func (s *JwtService) IsExpired(tokenString string) bool {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return true
	}

	return claims.ExpiresAt.Time.Before(time.Now())
}
