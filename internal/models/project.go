package models

import "time"


type Project struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"not null"`
	Description string

	TeamID uint
	Team   Team

	Tasks []Task

	Users []User `gorm:"many2many:user_projects;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}