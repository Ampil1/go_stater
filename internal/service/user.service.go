package service

import (
	"context"
	"errors"
	"fmt"
	"go-starter/internal/config"
	"go-starter/internal/model"
	"go-starter/internal/repository"
	"go-starter/pkg/utils"
)

type UserService struct {
	repo *repository.UserRepository
	cfg  *config.Config
}

func NewUserService(repo *repository.UserRepository,
	cfg *config.Config) *UserService {
	return &UserService{repo: repo, cfg: cfg}
}

// Register creates new user
func (s *UserService) Register(ctx context.Context,
	req model.RegisterRequest) (*model.User, error) {
	fmt.Printf("Registering user: %+v\n", req) // debug log
	// check email exists
	exists, err := s.repo.EmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Email exists: %v\n", exists)
	if exists {
		return nil, errors.New("email already registered")
	}

	// hash password
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	fmt.Printf("Hashed password: %s\n", hashed)
	// create user
	return s.repo.Create(ctx, req, hashed)
}

// Login validates credentials and returns token
func (s *UserService) Login(ctx context.Context,
	req model.LoginRequest) (*model.LoginResponse, error) {

	// find user
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// check password
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	// generate JWT
	token, err := utils.GenerateToken(
		user.ID, user.Email, user.Role,
		s.cfg.JWTSecret, s.cfg.JWTExpireHours,
	)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	// hide password
	user.Password = ""

	return &model.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// GetProfile returns user profile
func (s *UserService) GetProfile(ctx context.Context,
	userID string) (*model.User, error) {
	return s.repo.FindByID(ctx, userID)
}

// UpdateProfile updates user
func (s *UserService) UpdateProfile(ctx context.Context,
	userID string, req model.UpdateUserRequest) (*model.User, error) {
	return s.repo.Update(ctx, userID, req)
}

// GetAllUsers returns all users (admin)
func (s *UserService) GetAllUsers(ctx context.Context) ([]model.User, error) {
	return s.repo.GetAll(ctx)
}
