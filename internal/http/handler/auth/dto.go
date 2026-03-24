package auth

type newUser struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}

// Register
type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role" validate:"required,oneof=user admin"`
}

type registerResp struct {
	User newUser `json:"user"`
}

// Login
type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResp struct {
	Token string `json:"token"`
}

// DummyLogin
type dummyLoginReq struct {
	Role string `json:"role" validate:"required,oneof=user admin"`
}

type dummyLoginResp struct {
	Token string `json:"token"`
}
