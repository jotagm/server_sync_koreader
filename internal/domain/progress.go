package domain

import "time"

type Progress struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	Document   string    `json:"document"`
	Progress   string    `json:"progress"`
	Percentage float64   `json:"percentage"`
	Device     string    `json:"device"`
	UpdatedAt  time.Time `json:"updated_at"`
}
