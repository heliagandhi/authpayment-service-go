package response

type CreateTransactionResponse struct {
	ReferenceNo string  `json:"reference_no"`
	Status      string  `json:"status"`
	Amount      float64 `json:"amount"`
	PhoneNumber string  `json:"phone_number"`
	CreatedAt   string  `json:"created_at"`
	ExpiredAt   string  `json:"expired_at"`
}