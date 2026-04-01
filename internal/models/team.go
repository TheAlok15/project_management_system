package models

import "time"


type Team struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"unique;not null"`

	Users    []User
	Projects []Project

	CreatedAt time.Time
	UpdatedAt time.Time
}