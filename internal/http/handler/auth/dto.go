package auth

import "github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}

// Register
type RegistrReq struct {
	Email    string          `json:"email"`
	Password string          `json:"password"`
	Role     domain.RoleType `json:"role"`
}

type RegistrResp struct {
	User User `json:"user"`
}

// Login
type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResp struct {
	Token string `json:"token"`
}

// DummyLogin
type DummyLoginReq struct {
	Role domain.RoleType `json:"role"`
}

type DummyLoginResp struct {
	Token string `json:"token"`
}
