package request

type LinkageRequest struct {
	MerchantCode string `json:"merchant_code" binding:"required"`
}