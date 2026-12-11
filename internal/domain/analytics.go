package domain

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
