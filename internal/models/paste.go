package models

import (
	"time"

	"github.com/google/uuid"
)

type Paste struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Slug      string     `gorm:"uniqueIndex;size:10" json:"slug"`
	Title     string     `gorm:"size:255" json:"title"`
	Content   string     `gorm:"type:text" json:"content"`
	Language  string     `gorm:"size:50" json:"language"`
	ExpiresAt *time.Time `json:"expires_at"`
	Views     int        `gorm:"default:0" json:"views"`
	IsPrivate bool       `gorm:"default:false" json:"is_private"`
	CreatedAt time.Time  `json:"created_at"`
}
