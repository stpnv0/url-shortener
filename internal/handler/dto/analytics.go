package dto

import "time"

type AnalyticsResponse struct {
	Link        LinkInfo         `json:"link"`
	TotalClicks int              `json:"total_clicks"`
	Daily       []DailyStats     `json:"daily"`
	Monthly     []MonthlyStats   `json:"monthly"`
	UserAgents  []UserAgentStats `json:"user_agents"`
}

type LinkInfo struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type DailyStats struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type MonthlyStats struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

type UserAgentStats struct {
	UserAgent string `json:"user_agent"`
	Count     int    `json:"count"`
}
