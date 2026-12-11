package dto

import "time"

type ShortenRequest struct {
	URL         string `json:"url" binding:"required"`
	CustomAlias string `json:"custom_alias,omitempty"`
	FolderID    *int   `json:"folder_id"`
}

type UpdateLinkRequest struct {
	URL         *string `json:"url"`
	FolderID    *int    `json:"folder_id"`
	ClearFolder bool    `json:"clear_folder"`
	IsActive    *bool   `json:"is_active"`
}

type LinkResponse struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	FolderID    *int      `json:"folder_id"`
	ShortCode   string    `json:"short_code"`
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	IsActive    bool      `json:"is_active"`
	IsCustom    bool      `json:"is_custom"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LinkListResponse struct {
	Items  []LinkResponse `json:"items"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
