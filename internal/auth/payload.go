package auth

// LoginRequest represents credentials submitted during authentication.
// swagger:model AuthLoginRequest
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse contains data returned after a successful login.
// swagger:model AuthLoginResponse
type LoginResponse struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// RegisterRequest carries data that is required to create a new user account.
// swagger:model AuthRegisterRequest
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	Name     string `json:"name" validate:"required"`
}

// RegisterResponse contains user profile data produced after registration.
// swagger:model AuthRegisterResponse
type RegisterResponse struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}
