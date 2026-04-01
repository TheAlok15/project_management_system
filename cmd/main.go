package cmd

import (
	"log"

	"github.com/TheAlok15/project_management_system/internal/configuration"
	"github.com/TheAlok15/project_management_system/internal/database"
	"github.com/gin-gonic/gin"
	// "github.com/TheAlok15/project_management_system/internal/models"
)


func main(){

	cfg:= configuration.Loaded()

	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatal("database is not connected")
	}

	database.Migration(db)

	r := gin.Default()

	log.Printf("Server starting on : %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}


}