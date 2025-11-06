package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

// Define the addresses of ALL your backend services
const (
	userServiceAddress   = "http://localhost:8081" // Your user-service
	recipeServiceAddress = "http://localhost:8082" // Your recipe-service
	aiServiceAddress     = "http://localhost:8083" // Your ai-service
)

func main() {
	r := gin.Default()

	// --- Define Your API Routes ---

	// We group all routes under /api
	api := r.Group("/api")
	{
		// --- User Service Routes ---
		// All auth and user profile requests go to the user-service
		api.POST("/auth/verify", proxyTo(userServiceAddress))
		api.GET("/users/:id/profile", proxyTo(userServiceAddress))
		api.POST("/allergies", proxyTo(userServiceAddress))
		api.GET("/allergies", proxyTo(userServiceAddress))
		api.POST("/users/:id/allergies", proxyTo(userServiceAddress))
		api.POST("/temp-user", proxyTo(userServiceAddress))

		// --- Recipe Service Routes ---
		// All recipe saving/getting requests go to the recipe-service
		api.POST("/recipes", proxyTo(recipeServiceAddress))
		api.GET("/users/:id/recipes", proxyTo(recipeServiceAddress))

		// --- AI Service Route ---
		// All generation requests go to the ai-service
		api.POST("/generate", proxyTo(aiServiceAddress))
		api.GET("/models", proxyTo(aiServiceAddress))
	}

	// Add a test route for the gateway itself
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong from api-gateway"})
	})

	// Run the gateway on port 8080 (the default web port)
	fmt.Println("API Gateway running on http://localhost:8080")
	r.Run(":8080")
}

// proxyTo is a helper function that creates a new Gin handler
// for a specific target microservice.
func proxyTo(targetService string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Parse the target service's address
		targetUrl, err := url.Parse(targetService)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid service address"})
			return
		}

		// 2. Create a new "reverse proxy" request
		// We copy the URL path (e.g., "/api/auth/verify") from the original request
		req, err := http.NewRequest(c.Request.Method, targetUrl.String()+c.Request.URL.Path, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
			return
		}

		// 3. Copy all headers from the original request (React) to the new request (to the microservice)
		req.Header = c.Request.Header

		// 4. Send the new request
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to reach microservice: " + err.Error()})
			return
		}
		defer resp.Body.Close()

		// 5. Read the response from the microservice
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response from microservice"})
			return
		}

		// 6. Copy the microservice's headers, status code, and body
		// and send them all back to the original caller (React)
		for key, values := range resp.Header {
			for _, value := range values {
				c.Header(key, value)
			}
		}
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
}
