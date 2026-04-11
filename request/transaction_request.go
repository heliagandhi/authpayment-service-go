package request

type CreateTransactionRequest struct {
	ReferenceNo  string  `json:"reference_no" binding:"required"`
	MerchantCode string  `json:"merchant_code" binding:"required"`
	Amount       float64 `json:"amount" binding:"required"`
	PhoneNumber  string  `json:"phone_number" binding:"required"`
}