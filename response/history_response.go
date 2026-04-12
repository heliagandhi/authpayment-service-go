package response

type HistoryItem struct {
	ReferenceNo string  `json:"reference_no"`
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	CreatedAt   string  `json:"created_at"`
}

type HistoryResponse struct {
	PhoneNumber string        `json:"phone_number"`
	Data        []HistoryItem `json:"history_transaction"`
}