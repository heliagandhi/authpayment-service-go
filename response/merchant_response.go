package response

type MerchantResponse struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	MerchantCode string `json:"merchant_code"`
	Status       string `json:"status"`
}