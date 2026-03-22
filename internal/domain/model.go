package domian

import (
	"time"

	"github.com/google/uuid"
)

// User models
type roleType string

var (
	AdminType roleType
	UserType  roleType
)

type User struct {
	ID       uuid.UUID
	Email    string
	Role     roleType
	CreateAt time.Time
}

type CreateUser struct {
	Email    string
	Passowrd string
	Role     roleType
	CreateAt time.Time
}
