package controllers

import (
	"github.com/TheAlok15/project_management_system/internal/configuration"
	"github.com/TheAlok15/project_management_system/internal/models"
	"github.com/TheAlok15/project_management_system/internal/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)


type AuthHnadler struct{
	db *gorm.DB
	cfg *configuration.Configuration
}

var req struct{
	Name string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`

}

func  (h *AuthHnadler) Signup(c gin.Context){

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message" : "invalid request"})
		return
	}

	var existing models.User
	if err := h.db.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(400, gin.H{
			"message" : "email already exist",
		})
		return
	}

	var count int64
	h.db.Model(&models.User{}).Count(&count)

	role := "user"
	if count == 0 {
		role = "admin"
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 8)

	user := models.User{
		Name : req.Name,
		Email: req.Email,
		Password :string(hashed),
		Role: role,
}

if err := h.db.Create(&user).Error; err != nil{
	c.JSON(500, gin.H{"error": "failed to create user"})
		return
}

	token, err := utils.GenerateToken(user.ID, role, h.cfg.JWTSECRETKEY)
	if err != nil {
		c.JSON(500, gin.H{
			"message" : "Failed to generate the key ",
		})
		return
	}


c.JSON(201, gin.H{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
		"token": token,
	})





}