package response

type HistoryItem struct {
	Type      string  `json:"type"`
	Amount    float64 `json:"amount"`
	CreatedAt string  `json:"created_at"`
}