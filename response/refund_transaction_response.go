package response

type RefundTransactionResponse struct {
	ReferenceNo    string  `json:"reference_no"`
	Status         string  `json:"status"`
	Amount         float64 `json:"amount"`
	RefundedAmount float64 `json:"refunded_amount"`
	PhoneNumber    string  `json:"phone_number"`
	CreatedAt      string  `json:"created_at"`
	CapturedAt     string  `json:"captured_at"`
	RefundedAt     string  `json:"refunded_at"`
}