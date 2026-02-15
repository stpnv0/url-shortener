package domain

import "time"

type Link struct {
	ID          int
	ShortCode   string
	OriginalURL string
	IsCustom    bool
	CreatedAt   time.Time
}

type Click struct {
	ID        int
	LinkID    int
	UserAgent string
	IPAddress string
	ClickedAt time.Time
}

type DailyStats struct {
	Date  string
	Count int
}

type MonthlyStats struct {
	Month string
	Count int
}

type UserAgentStats struct {
	UserAgent string
	Count     int
}

type AnalyticsReport struct {
	Link        Link
	TotalClicks int
	Daily       []DailyStats
	Monthly     []MonthlyStats
	UserAgents  []UserAgentStats
}
