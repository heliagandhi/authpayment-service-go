package request

type HistoryRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`

	StartDate string `json:"start_date" binding:"required"`

	EndDate string `json:"end_date" binding:"required"`
}