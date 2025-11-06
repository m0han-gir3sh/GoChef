package main

import (
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	// 1. Connect to the database
	ConnectDatabase()

	// 2. Create the Gin server
	r := gin.Default()

	// 3. Define your API routes
	api := r.Group("/api")
	{
		// POST /api/recipes - Saves a new recipe
		api.POST("/recipes", createRecipe)

		api.GET("recipes", getAllRecipe)
		// GET /api/users/:id/recipes - Gets all recipes for a specific user
		api.GET("/users/:id/recipes", getUserRecipes)
	}

	// 4. Run the server on a new port
	log.Println("Recipe-service running on http://localhost:8082")
	r.Run(":8082")
}

// createRecipe handles saving a new recipe
func createRecipe(c *gin.Context) {
	var recipe Recipe
	if err := c.BindJSON(&recipe); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		log.Println("Invalid input:", err)
		return
	}

	// In a real system, we'd get the UserID from a secure JWT token.
	// For now, we trust the frontend to send it in the JSON body.
	if recipe.UserID == 0 {
		c.JSON(400, gin.H{"error": "UserID is required"})
		log.Println("UserID is required")
		return
	}

	result := DB.Create(&recipe)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Could not save recipe"})
		log.Println("Could not save recipe:", result.Error)
		return
	}

	c.JSON(201, recipe) // 201 "Created"
}

// getUserRecipes finds all recipes for a user
func getUserRecipes(c *gin.Context) {
	userID := c.Param("id")
	var recipes []Recipe

	// Find all recipes where the user_id column matches
	DB.Where("user_id = ?", userID).Find(&recipes)

	c.JSON(200, recipes)
}
func getAllRecipe(c *gin.Context) {
	var recipes []Recipe
	if err := DB.Find(&recipes).Error; err != nil {
		log.Println("Error:", err)
		return
	}
	c.JSON(200, recipes)
}
