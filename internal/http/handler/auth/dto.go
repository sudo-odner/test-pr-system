package auth

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}

// Register
type RegisterReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role" validate:"required,oneof=user admin"`
}

type RegisterResp struct {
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
	Role string `json:"role" validate:"required,oneof=user admin"`
}

type DummyLoginResp struct {
	Token string `json:"token"`
}
