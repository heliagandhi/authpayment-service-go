package response

type TopupResponse struct {
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}