package request

type BalanceRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}