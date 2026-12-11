package domain

import "time"

type Link struct {
	ID          int
	UserID      int
	FolderID    *int
	ShortCode   string
	OriginalURL string
	IsCustom    bool
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UpdateLink struct {
	OriginalURL *string
	FolderID    *int
	ClearFolder bool
	IsActive    *bool
}
