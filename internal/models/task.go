package models

import "time"


type Task struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"not null"`
	Description string

	Status string `gorm:"type:varchar(20);default:'todo'"` // todo, in_progress, done

	ProjectID uint
	Project   Project

	AssignedToID uint
	AssignedTo   User

	CreatedByID uint
	CreatedBy   User

	CreatedAt time.Time
	UpdatedAt time.Time
}