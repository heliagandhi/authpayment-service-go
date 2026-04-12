package response

type RegisterResponse struct {
	Username string `json:"username"`
}

type LoginResponse struct {
	Token     string `json:"access_token"`
	TokenType string `json:"token_type"`
	ExpiredAt string `json:"expired_at"`
}