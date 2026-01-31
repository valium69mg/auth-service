package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
}

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}

	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, status, created_at)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`,
		user.ID, user.Email, user.PasswordHash, user.Status, user.CreatedAt,
	)
	return err
}

func (r *UserRepository) Update(ctx context.Context, user *User) (*User, error) {
	err := r.db.QueryRow(ctx, `
        UPDATE users
        SET email = $2, password_hash = $3, status = $4
        WHERE id = $1
        RETURNING id, email, status, created_at
    `,
		user.ID, user.Email, user.PasswordHash, user.Status,
	).Scan(&user.ID, &user.Email, &user.Status, &user.CreatedAt)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, status, created_at
		FROM users
		WHERE id = $1
	`, id)

	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.CreatedAt); err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, status, created_at
		FROM users
		WHERE email = $1
	`, email)

	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetAll(ctx context.Context, offset, limit int) ([]User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, email, password_hash, status, created_at
		FROM users
		ORDER BY created_at DESC
		OFFSET $1 LIMIT $2
	`, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	var deletedID uuid.UUID

	err := r.db.QueryRow(ctx, `
		DELETE FROM users
		WHERE id = $1
		RETURNING id
	`, id).Scan(&deletedID)

	if err != nil {
		return uuid.Nil, err
	}

	return deletedID, nil
}
