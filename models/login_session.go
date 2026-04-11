package models

import "time"

type LoginSession struct {
	ID         int
	ConsumerID int
	Token      string
	ExpiredAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}