package model

import "time"

type PairRecord struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	PairCode  string    `gorm:"uniqueIndex;not null"`
	Status    string    `gorm:"default:pending"`
	CreatedAt time.Time
	ExpiresAt time.Time
}
