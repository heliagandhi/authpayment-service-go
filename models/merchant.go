package models

import "time"

const (
	MerchantActive    = "ACTIVE"
	MerchantSuspended = "SUSPENDED"
)

type Merchant struct {
	ID           int
	Name         string
	MerchantCode string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}