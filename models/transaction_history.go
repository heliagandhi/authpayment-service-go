package models

import "time"

type TransactionHistory struct {
	ID               int
	ConsumerID       int
	ReferenceNo 	 string
	TransactionID    *int
	Type             string
	Amount           float64
	BalanceBefore    float64
	BalanceAfter     float64
	CreatedAt        time.Time
}

// History Type
const (
	HistoryDebit  = "DEBIT"
	HistoryCredit = "CREDIT"
)