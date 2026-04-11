package models

import "time"

type Topup struct {
	ID         int
	ConsumerID int
	Amount     float64
	Status     string
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

// Topup Status
const (
	TopupSuccess = "SUCCESS"
	TopupFailed  = "FAILED"
)