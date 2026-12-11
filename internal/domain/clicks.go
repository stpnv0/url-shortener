package domain

import "time"

type Click struct {
	ID        int
	LinkID    int
	UserAgent string
	IPAddress string
	ClickedAt time.Time
}
