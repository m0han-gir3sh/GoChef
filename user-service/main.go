package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
)

// 1. User Model
type User struct {
	gorm.Model
	GoogleUserID string `gorm:"uniqueIndex"`
	Email        string `gorm:"uniqueIndex"`
	DisplayName  string
	Allergies    []Allergy `gorm:"many2many:user_allergies;"`
}

// 2. Allergy Model (The "Master List")
type Allergy struct {
	gorm.Model
	Name string `gorm:"uniqueIndex"`
}

func main() {
	ConnectDatabase()
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong from user-service",
		})
	})

	api := router.Group("/api")
	{

		// POST /api/auth/verify - Handles Google SSO login/signup
		api.POST("/auth/verify", handleAuthVerify)

		// POST /api/allergies - Creates a new allergy (and cleans it)
		api.POST("/allergies", createMasterAllergy)

		// GET /api/allergies - Gets the full list of allergies
		api.GET("/allergies", getAllergy)

		// GET /api/users/1/profile - Gets a user and their allergies
		api.GET("/users/:id/profile", getUserProfile)

		// POST /api/users/1/allergies - Links an allergy to a user
		api.POST("/users/:id/allergies", addUserAllergy)

		// POST /api/temp-user - A test route to create a user
		api.POST("/temp-user", tempCreateUser)

	}

	fmt.Println("user-service is running on port http://localhost:8081")
	err := router.Run(":8081")
	if err != nil {
		log.Println("Failed to start user-service")
		return
	}

}
