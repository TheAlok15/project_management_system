package database

import (
	"log"

	"github.com/TheAlok15/project_management_system/internal/models"
	"gorm.io/gorm"
)


func Migration(db *gorm.DB){
	err := db.AutoMigrate(&models.User{}, &models.Team{},models.Project{}, models.Task{},)

	if err != nil {
		log.Fatal("Migration failed", err)
	}

	log.Println("Dtabase migrated successfully")
}