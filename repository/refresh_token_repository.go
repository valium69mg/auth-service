package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) CreateRefreshToken(ctx context.Context, refreshToken *RefreshToken) error {

	_, err := r.db.Exec(ctx, `INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, revoked, created_at)
	 		VALUES ($1, $2, $3, $4, $5, $6) 
		`, refreshToken.ID, refreshToken.UserID, refreshToken.TokenHash, refreshToken.ExpiresAt,
		refreshToken.Revoked, refreshToken.CreatedAt)

	return err
}

func (r *RefreshTokenRepository) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE refresh_tokens SET revoked = TRUE WHERE id = $1`, id)
	return err
}

func (r *RefreshTokenRepository) RevokeAllRefreshTokens(ctx context.Context, userId uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE refresh_tokens SET revoked = TRUE WHERE user_id = $1`, userId)
	return err
}

func (r *RefreshTokenRepository) GetRefreshTokensByUser(ctx context.Context, userId uuid.UUID) ([]RefreshToken, error) {
	rows, err := r.db.Query(ctx, `SELECT id, user_id, token_hash, expires_at, revoked, created_at FROM refresh_tokens WHERE user_id = $1`,
		userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refreshTokens := []RefreshToken{}
	for rows.Next() {
		var rt RefreshToken
		if err := rows.Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.Revoked, &rt.CreatedAt); err != nil {
			return nil, err
		}
		refreshTokens = append(refreshTokens, rt)
	}
	return refreshTokens, nil
}

func (r *RefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	row := r.db.QueryRow(ctx, `SELECT id, user_id, token_hash, expires_at, revoked, created_at FROM refresh_tokens WHERE token_hash = $1`,
		tokenHash)
	var rt RefreshToken
	if err := row.Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.Revoked, &rt.CreatedAt); err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *RefreshTokenRepository) DeleteRefreshTokenById(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE id = $1`, id)
	return err
}
