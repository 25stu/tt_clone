package account

import (
	"context"
	"errors"
	"strings"

	"feedsystem_new/internal/auth"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	repo      *Repository
	jwtSecret string
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if len(username) < 3 {
		return errors.New("username too short")
	}
	if len(password) < 6 {
		return errors.New("password too short")
	}

	_, err := s.repo.FindByUsername(ctx, username)
	if err == nil {
		return errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.Create(ctx, &Account{
		Username: username,
		Password: string(hash),
	})
}

func (s *Service) Login(ctx context.Context, username, password string) (string, *Account, error) {
	account, err := s.repo.FindByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(password)); err != nil {
		return "", nil, errors.New("invalid username or password")
	}
	token, err := auth.Generate(s.jwtSecret, account.ID, account.Username)
	if err != nil {
		return "", nil, err
	}
	if err := s.repo.UpdateToken(ctx, account.ID, token); err != nil {
		return "", nil, err
	}
	return token, account, nil
}

func (s *Service) Logout(ctx context.Context, accountID uint) error {
	return s.repo.UpdateToken(ctx, accountID, "")
}

func (s *Service) FindByID(ctx context.Context, id uint) (*Account, error) {
	return s.repo.FindByID(ctx, id)
}
