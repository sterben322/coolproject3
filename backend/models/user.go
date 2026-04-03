package models

import (
    "time"
    "github.com/google/uuid"
)

type User struct {
    ID              uuid.UUID  `json:"id"`
    FullName        string     `json:"full_name"`
    CompanyName     string     `json:"company_name"`
    Email           string     `json:"email"`
    PasswordHash    string     `json:"-"`
    IsActive        bool       `json:"is_active"`
    IsVerified      bool       `json:"is_verified"`
    LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
    CreatedAt       time.Time  `json:"created_at"`
}

type RegisterRequest struct {
    FullName    string `json:"full_name" binding:"required"`
    CompanyName string `json:"company_name" binding:"required"`
    Email       string `json:"email" binding:"required,email"`
    Password    string `json:"password" binding:"required,min=6"`
    Terms       bool   `json:"terms" binding:"required"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
    Captcha  string `json:"captcha" binding:"required"`
}

type LoginResponse struct {
    Token     string `json:"token"`
    User      User   `json:"user"`
    ExpiresIn int64  `json:"expires_in"`
}