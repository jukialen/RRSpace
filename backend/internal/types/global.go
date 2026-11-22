package globalTypes

type RegisterRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
    Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type AuthRegisterResponse struct {
	Status string        `json:"status"`
	User   *UserResponse `json:"user,omitempty"`
	Token  string        `json:"token,omitempty"`
}

type AuthLoginResponse struct {
	Status string        `json:"status"`
	Session string        `json:"session,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}