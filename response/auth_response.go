package response

type RegisterResponse struct {
	Username string `json:"username"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiredAt string `json:"expired_at"`
}