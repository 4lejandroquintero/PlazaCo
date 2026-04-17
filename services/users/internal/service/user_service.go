package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"plazaco/services/users/internal/domain"
	"plazaco/services/users/internal/repository"
)

type UserService struct {
	repo *repository.PostgresUserRepository
}

func NewUserService(repo *repository.PostgresUserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, in domain.RegisterInput) (domain.User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	fullName := strings.TrimSpace(in.FullName)
	if err := validateRegister(email, fullName); err != nil {
		return domain.User{}, err
	}
	taken, err := s.repo.EmailExists(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	if taken {
		return domain.User{}, repository.ErrEmailTaken
	}
	return s.repo.Create(ctx, email, fullName)
}

func (s *UserService) GetUser(ctx context.Context, id int64) (domain.User, error) {
	if id <= 0 {
		return domain.User{}, errors.New("invalid user id")
	}
	return s.repo.GetByID(ctx, id)
}

func validateRegister(email, fullName string) error {
	if fullName == "" {
		return errors.New("full_name is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("invalid email")
	}
	return nil
}
