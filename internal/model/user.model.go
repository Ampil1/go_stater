package model

import "time"

// User DB model
type User struct {
	ID        string    `json:"id"        db:"id"`
	Name      string    `json:"name"      db:"name"`
	Email     string    `json:"email"     db:"email"`
	Password  string    `json:"-"         db:"password"` // never expose!
	Phone     string    `json:"phone"     db:"phone"`
	Role      string    `json:"role"      db:"role"`
	IsActive  bool      `json:"isActive"  db:"is_active"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// RegisterRequest incoming register payload
type RegisterRequest struct {
	Name     string `json:"name"     binding:"required,min=2,max=50"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone"    binding:"required"`
}

// LoginRequest incoming login payload
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse response after login
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UpdateUserRequest update payload
type UpdateUserRequest struct {
	Name  string `json:"name"  binding:"omitempty,min=2"`
	Phone string `json:"phone" binding:"omitempty"`
}
