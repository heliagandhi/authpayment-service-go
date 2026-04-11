package models

import "time"

const (
	ConsumerActive = "ACTIVE"
	ConsumerClosed = "CLOSED"
)

type Consumer struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	PhoneNumber  string     `json:"phone_number"`
	Balance      float64    `json:"balance"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}