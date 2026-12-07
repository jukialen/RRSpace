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
	ID    string `json:"id"`
	Email string `json:"email"`
	Session string `json:"session"`
}

type AuthRegisterResponse struct {
	Status string        `json:"status"`
	User   *UserResponse `json:"user,omitempty"`
	Token  string        `json:"token,omitempty"`
}

type AuthLoginResponse struct {
	Error   nil    `json:"-"`
	Message nil    `json:"-"`
	User   *UserResponse `json:"user,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	User   *UserResponse `json:"user,omitempty"`
}


//USER
type UserProfileResponse struct {
	ID string `json:"id"`
	Email string `json:"email"`
	Name string `json:"name"`
	ProfilePic string `json:"profilePic"`
}
