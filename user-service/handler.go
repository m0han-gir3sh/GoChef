package main

import (
	"errors"
	"golang.org/x/net/context"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"log"
	"strings"

	"github.com/gertd/go-pluralize"
	"github.com/gin-gonic/gin"
	"google.golang.org/api/idtoken"
	"gorm.io/gorm"
)

var pluralClient = pluralize.NewClient()

const GOOGLE_CLIENT_ID = "1055959445357-tv2tte6v4a5dtgs32s8efteg506g1g36.apps.googleusercontent.com"

type allergyInput struct {
	Name string `json:"name"`
}
type authRequest struct {
	Token string `json:"token"`
}

func handleAuthVerify(c *gin.Context) {
	var req authRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input, a token is required"})
		log.Println("Invalid input, a token is required:", err)
		return
	}

	payload, err := idtoken.Validate(context.Background(), req.Token, GOOGLE_CLIENT_ID)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid token"})
		log.Println("Invalid token:", err)
		return
	}
	googleId := payload.Subject
	email := payload.Claims["email"].(string)
	displayName := payload.Claims["name"].(string)

	var user User
	result := DB.Where(User{GoogleUserID: googleId}).FirstOrCreate(
		&user, User{
			GoogleUserID: googleId,
			Email:        email,
			DisplayName:  displayName,
		})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Failed to create user"})
		log.Println("Failed to create user:", result.Error)
		return
	}
	log.Printf("Created new user: %s (ID: %d)", user.DisplayName, user.ID)
	c.JSON(200, user)

}

// createMasterAllergy handles "POST /api/allergies"
// This is your "sanitization and mapping" logic.
func createMasterAllergy(c *gin.Context) {
	var input allergyInput
	if err := c.BindJSON(&input); err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid Input",
			"details": err.Error(),
		})
		log.Println("Invalid Input:", err.Error())
		return
	}
	name := strings.ToLower(strings.TrimSpace(input.Name))
	if len(name) <= 1 {
		c.JSON(400, gin.H{"error": "Allergy name must be at least 2 characters long"})
		log.Println("Allergy name must be at least 2 characters long")
		return
	}
	name = pluralClient.Singular(name)
	name = cases.Title(language.English).String(name)
	if name == "" {
		c.JSON(400, gin.H{
			"error": "Allergy name can't be empty",
		})
		log.Println("Allergy name can't be empty")
		return
	}
	allergy := Allergy{Name: name}
	result := DB.Where(Allergy{Name: name}).FirstOrCreate(&allergy)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create allergy",
		})
		log.Println("Failed to create allergy:", result.Error)
		return
	}
	if result.RowsAffected > 0 {
		// A new allergy was CREATED
		log.Printf("Created new allergy: %s (ID: %d)", allergy.Name, allergy.ID)
		// 201 "Created" is the correct HTTP status
		c.JSON(201, allergy)
	} else {
		// The allergy was FOUND (it already existed)
		log.Printf("Found existing allergy: %s (ID: %d)", allergy.Name, allergy.ID)
		// 200 "OK" is correct
		c.JSON(200, allergy)
	}
}

// getAllergies handles "GET /api/allergies"
// This sends the full master list to your React app's search box
func getAllergy(c *gin.Context) {
	var allergies []Allergy
	DB.Find(&allergies)
	c.JSON(200, allergies)
}

// getUserProfile handles "GET /api/users/:id/profile"
// This gets a user AND all their associated allergies.
func getUserProfile(c *gin.Context) {
	var user User
	userID := c.Param("id") // Gets the ":id" from the URL

	// .Preload("Allergies") tells GORM to also run the second query
	// on the "user_allergies" join table to find all linked allergies.
	result := DB.Preload("Allergies").First(&user, userID)

	// 1. Check if an error *DID* happen
	if result.Error != nil {
		// 2. If the error was "record not found"
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"error": "User not found"})
			log.Println("User not found:", result.Error)
			return
		}

		// 3. For any other database error
		c.JSON(500, gin.H{"error": "Database error"})
		log.Println("Database error:", result.Error)
		return
	}

	// 4. If there was NO error, return the user
	c.JSON(200, user)
}

type userAllergyInput struct {
	AllergyId string `json:"allergyId"`
}

// addUserAllergy handles "POST /api/users/:id/allergies"
// This creates the link in the "user_allergies" join table.
func addUserAllergy(c *gin.Context) {
	var user User
	userId := c.Param("id")
	if err := DB.First(&user, userId).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		log.Println("User not found:", err)
		return
	}
	var input userAllergyInput
	var allergy Allergy
	if err := c.BindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input, expected allergy_id"})
		log.Println("Invalid input, expected allergy_id:", err)
		return
	}
	if err := DB.First(&allergy, input.AllergyId).Error; err != nil {
		c.JSON(404, gin.H{"error": "Allergy not found in master list"})
		log.Println("Allergy not found in master list:", err)
		return
	}
	err := DB.Model(&user).Association("Allergies").Append(&allergy)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not add allergy to user"})
		log.Println("Could not add allergy to user:", err)
		return
	}
	DB.Preload("Allergies").First(&user, userId)
	c.JSON(200, user)

}

// tempCreateUser handles "POST /api/temp-user"
// This is a temporary way for us to create a user for testing.
// We will replace this with our real Google Auth handler.
// --- Temporary Test Handler ---
// --- Temporary Test Handler ---

func tempCreateUser(c *gin.Context) {
	var input struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"` // Match Postman's "display_name"
	}

	if err := c.BindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "bad input"})
		return
	}

	user := User{
		Email:        input.Email,
		DisplayName:  input.DisplayName,
		GoogleUserID: input.Email, // <-- THIS IS THE FIX
	}

	// --- THIS IS THE ERROR CHECK ---
	result := DB.Create(&user)
	if result.Error != nil {
		// If the error is a duplicate email, tell the user.
		if strings.Contains(result.Error.Error(), "duplicate key") {
			c.JSON(409, gin.H{"error": "User with this email/GoogleID already exists."})
			return
		}
		// For any other error
		c.JSON(500, gin.H{"error": "Could not create user"})
		return
	}

	// Success! The 'user' variable now has the real ID.
	c.JSON(200, user)
	log.Printf("Created temporary user with ID: %d", user.ID)
}
