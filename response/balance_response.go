package response

type BalanceResponse struct {
	Name        string  `json:"name"`
	PhoneNumber string  `json:"phone_number"`
	Balance     float64 `json:"balance"`
}