package globalTypes

//AUTH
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
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Session string `json:"session"`
}

type AuthRegisterResponse struct {
	Status int `json:"status"`
}

type AuthLoginResponse struct {
	Status  string        `json:"status"`
	Error   nil           `json:"-"`
	Message nil           `json:"-"`
	User    *UserResponse `json:"user"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}


//USER
type UserProfileResponse struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	ProfilePic string `json:"profilePic"`
}
