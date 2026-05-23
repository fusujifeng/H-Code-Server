package model

import "time"

type Message struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	PairCode  string    `gorm:"index;not null"`
	Seq       int64     `gorm:"not null"`
	Type      string    `gorm:"not null"`
	Payload   string    `gorm:"type:text"`
	CreatedAt time.Time
}
