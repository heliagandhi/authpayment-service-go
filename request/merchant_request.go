package request

type CreateMerchantRequest struct {
	Name         string `json:"name" binding:"required"`
	MerchantCode string `json:"merchant_code" binding:"required"`
}