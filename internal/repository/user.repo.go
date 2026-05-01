package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-starter/internal/model"
	"time"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts new user
func (r *UserRepository) Create(ctx context.Context,
	req model.RegisterRequest, hashedPassword string) (*model.User, error) {

	user := &model.User{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		Phone:     req.Phone,
		Role:      "user",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `
		INSERT INTO users (id, name, email, password, phone, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Name, user.Email,
		user.Password, user.Phone, user.Role,
		user.IsActive, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// FindByEmail finds user by email
func (r *UserRepository) FindByEmail(ctx context.Context,
	email string) (*model.User, error) {

	user := &model.User{}
	query := `
		SELECT id, name, email, password, phone, role, is_active, created_at, updated_at
		FROM users WHERE email = $1 AND is_active = true
	`
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email,
		&user.Password, &user.Phone, &user.Role,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// FindByID finds user by ID
func (r *UserRepository) FindByID(ctx context.Context,
	id string) (*model.User, error) {

	user := &model.User{}
	query := `
		SELECT id, name, email, phone, role, is_active, created_at, updated_at
		FROM users WHERE id = $1 AND is_active = true
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email,
		&user.Phone, &user.Role,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// EmailExists checks if email already registered
func (r *UserRepository) EmailExists(ctx context.Context,
	email string) (bool, error) {

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	return exists, err
}

// Update updates user fields
func (r *UserRepository) Update(ctx context.Context,
	id string, req model.UpdateUserRequest) (*model.User, error) {

	query := `
		UPDATE users SET name=$1, phone=$2, updated_at=$3
		WHERE id=$4
	`
	_, err := r.db.ExecContext(ctx, query,
		req.Name, req.Phone, time.Now(), id,
	)
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

// GetAll returns all users (admin only)
func (r *UserRepository) GetAll(ctx context.Context) ([]model.User, error) {
	query := `
		SELECT id, name, email, phone, role, is_active, created_at, updated_at
		FROM users ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(
			&u.ID, &u.Name, &u.Email,
			&u.Phone, &u.Role,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
