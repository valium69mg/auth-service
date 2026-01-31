package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/valium69mg/auth-service/dto"
	"github.com/valium69mg/auth-service/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, email, password string) (*dto.UserIdDTO, error) {
	validPassword := email != "" || password != ""
	if !validPassword {
		return nil, errors.New("email and password are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &repository.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hash),
		Status:       "active",
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return &dto.UserIdDTO{ID: user.ID.String()}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, user *repository.User) (*dto.UserDTO, error) {
	if user.PasswordHash != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
	}
	u, err := s.repo.Update(ctx, user)
	if err != nil {
		return nil, err
	}
	mappedUser := mapUserToUserDTO(u)
	return mappedUser, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserDTO, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	mappedUser := mapUserToUserDTO(u)
	return mappedUser, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*dto.UserDTO, error) {
	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	mappedUser := mapUserToUserDTO(u)
	return mappedUser, nil
}

func (s *UserService) GetAllUsers(ctx context.Context, offset, limit int) ([]dto.UserDTO, error) {
	users, err := s.repo.GetAll(ctx, offset, limit)
	if err != nil {
		return nil, err
	}

	mappedUsers := make([]dto.UserDTO, len(users))

	for i, u := range users {
		mappedUsers[i] = *mapUserToUserDTO(&u)
	}

	return mappedUsers, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) (*dto.UserIdDTO, error) {
	uId, err := s.repo.DeleteByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.UserIdDTO{ID: uId.String()}, nil
}

func (s *UserService) ValidateCredentials(ctx context.Context, email string, password string) (*repository.User, error) {

	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if user.Status != "active" {
		return nil, errors.New("user is inactive")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func mapUserToUserDTO(u *repository.User) *dto.UserDTO {
	return &dto.UserDTO{
		UserIdDTO: dto.UserIdDTO{ID: u.ID.String()},
		Email:     u.Email,
		Status:    u.Status,
		CreatedAt: u.CreatedAt.Format(dto.TimeFormatStr),
	}
}
