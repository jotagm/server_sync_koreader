package domain

import "time"

type Delivery struct {
	ID        int
	UserID    int
	Filename  string
	Content   []byte
	Delivered bool
	CreatedAt time.Time
}
