package models

type Tab struct {
	ID     string `gorm:"type:text;primaryKey" json:"id"`
	UserID uint   `gorm:"index" json:"user_id"`
	Name   string `gorm:"size:255" json:"name"`
}
