package models

type Document struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint
	TabID     string `gorm:"type:text"`
	Source    string
	Content   string
	Embedding []byte
}
