package dto

// ShortenRequest — POST /api/shorten.
type ShortenRequest struct {
	URL         string `json:"url" binding:"required,max=2048"`
	CustomAlias string `json:"custom_alias,omitempty" binding:"omitempty,min=3,max=32"`
}

// ShortenResponse — POST /api/shorten.
type ShortenResponse struct {
	ShortURL  string `json:"short_url"`
	ShortCode string `json:"short_code"`
}
