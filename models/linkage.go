package models

import "time"

type ConsumerMerchantLinkage struct {
	ID         int
	ConsumerID int
	MerchantID int
	Status     string
	LinkedAt   time.Time
	UnlinkedAt *time.Time
}

// Linkage Status
const (
	LinkageLinked   = "LINKED"
	LinkageUnlinked = "UNLINKED"
)