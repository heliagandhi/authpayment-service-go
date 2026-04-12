package response

type InquiryTransactionResponse struct {
	ReferenceNo string  `json:"reference_no"`
	Status      string  `json:"status"`
	Amount      float64 `json:"amount"`

	PhoneNumber string `json:"phone_number"`

	CreatedAt  string `json:"created_at"`
	CapturedAt string `json:"captured_at,omitempty"`
	RefundedAt string `json:"refunded_at,omitempty"`
	VoidedAt   string `json:"voided_at,omitempty"`
}

//omitempty => supaya field kosong tidak tampil