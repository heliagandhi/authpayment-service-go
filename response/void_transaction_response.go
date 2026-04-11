package response

type VoidTransactionResponse struct {
	ReferenceNo string `json:"reference_no"`
	Status      string `json:"status"`
	Amount      float64 `json:"amount"`
	PhoneNumber string `json:"phone_number"`
	VoidAt      string `json:"void_at"`
}