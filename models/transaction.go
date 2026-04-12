package models

import "time"

type Transaction struct {
	ID int

	ReferenceNo string

	ConsumerID int
	MerchantID int

	Amount float64

	RefundedAmount float64

	Status string

	CreatedAt time.Time
	ExpiredAt time.Time
	UpdatedAt *time.Time
	CapturedAt *time.Time
	RefundedAt *time.Time
	VoidedAt *time.Time
	DeletedAt *time.Time
}

const (
	TransactionInitiated     = "INITIATED"
	TransactionCaptured      = "CAPTURED"
	TransactionReserveRefund = "RESERVE_REFUND"
	TransactionRefunded      = "REFUNDED"
	TransactionVoid          = "VOID"
)

// set expired auth
const TransactionExpiryMinutes = 15