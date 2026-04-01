package models

import "time"


type User struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string
	Email     string    `gorm:"unique;not null"`
	Password  string
	Role      string    `gorm:"type:varchar(20);default:'user'"` // admin/user

	TeamID    *uint
	Team      Team

	// Relations
	AssignedTasks []Task `gorm:"foreignKey:AssignedToID"`
	CreatedTasks  []Task `gorm:"foreignKey:CreatedByID"`

	Projects []Project `gorm:"many2many:user_projects;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}