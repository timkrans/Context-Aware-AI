package models

import "time"

type Memory struct {
	ID        uint      `gorm:"primaryKey"`
	Text      string
	Embedding []byte    `gorm:"type:blob"`
	UserID    uint      `gorm:"index"`
	TabID     string    `gorm:"type:text;index"`
	CreatedAt time.Time
}
