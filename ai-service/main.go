package main

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"golang.org/x/net/context"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

const userServiceAddress = "http://localhost:8081"

type GenerateRequest struct {
	UserId      uint     `json:"user_id"`
	Ingredients []string `json:"ingredients"`
	RequestType string   `json:"request_type"`
	DishName    string   `json:"dish_name"`
}
type UserProfileResponse struct {
	Allergies []AllergyResponse `json:"Allergies"`
}
type AllergyResponse struct {
	Name string `json:"Name"`
}

func handleGenerateRecipe(c *gin.Context) {
	var req GenerateRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		log.Println("Invalid input:", err)
		return
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GOOGLE_API_KEY not set"})
		log.Println("GOOGLE_API_KEY not set")
		return
	}
	allergyList, err := getUserAllergies(req.UserId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not get user allergies"})
		log.Println("Could not get user allergies:", err)
		return
	}
	prompt := buildSmartPrompt(req, allergyList)
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create AI Client"})
		log.Println("Failed to create AI Client:", err)
		return
	}
	model := client.GenerativeModel("gemini-pro-latest")
	model.GenerationConfig.ResponseMIMEType = "application/json"

	parts := []genai.Part{
		genai.Text("You are a master chef. Generate a recipe as a JSON object with keys: title (string), ingredients (array of strings), instructions (array of strings)."),
		genai.Text(prompt),
	}
	resp, err := model.GenerateContent(ctx, parts...)
	if err != nil {
		log.Printf("Gemini generation error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to generate recipe from AI"})
		return
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI returned an empty response"})
		return
	}

	c.JSON(200, gin.H{
		"recipe_text": resp.Candidates[0].Content.Parts[0],
	})
}
func getUserAllergies(userId uint) ([]string, error) {
	url := fmt.Sprintf("%s/api/users/%d/profile", userServiceAddress, userId)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user service: %w", err)
	}
	bodyy, _ := io.ReadAll(resp.Body)
	var profile UserProfileResponse
	if err := json.Unmarshal(bodyy, &profile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user profile: %w", err)
	}
	var allergies []string
	for _, allergy := range profile.Allergies {
		allergies = append(allergies, allergy.Name)
	}
	return allergies, nil
}
func buildSmartPrompt(req GenerateRequest, allergies []string) string {
	var prompt string
	if req.RequestType == "pantry" {
		prompt = fmt.Sprintf("Generate a recipe using only these ingredients: %s.The dish should be Easy to cook, healthy and tasty", strings.Join(req.Ingredients, ", "))
	} else {
		prompt = fmt.Sprintf("Generate a recipe for the dish which should be absolute masterpiece, perfected with deatiled, easy to cook, healthy and tasty: %s.", req.DishName)
	}
	if len(allergies) > 0 {
		prompt += fmt.Sprintf(" CRITICAL: The user is allergic to %s. The recipe must not contain any of these.", strings.Join(allergies, ", "))
	}
	return prompt
}
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/generate", handleGenerateRecipe)
		api.GET("/models", listModels) // <-- ADD THIS LINE
	}

	// Run this service on its own port
	fmt.Println("AI-service running on http://localhost:8083")
	r.Run(":8083")
}
func listModels(c *gin.Context) {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		c.JSON(500, gin.H{"error": "GOOGLE_API_KEY is not set"})
		return
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create client"})
		return
	}
	defer client.Close()

	// This is how you list the models
	iter := client.ListModels(ctx)
	var models []string

	for {
		m, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Printf("Failed to list models: %v", err)
			c.JSON(500, gin.H{"error": "Failed to list models"})
			return
		}

		// Log and save the model name
		log.Printf("Found model: %s", m.Name)
		models = append(models, m.Name)
	}

	c.JSON(200, gin.H{"models": models})
}
