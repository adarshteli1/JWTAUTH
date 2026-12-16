package main

import (
	"JWTAUTH/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const version = "1.0.0"

func main() {

	err := godotenv.Load(".env")

	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	SecretKey := os.Getenv("SECRET_KEY")
	if SecretKey == "" {
		log.Fatal("Error Loading the SecretKey")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	router := gin.New()
	router.Use(gin.Logger())

	routes.AuthRoutes(router, SecretKey)
	routes.UserRoutes(router, SecretKey)
	router.GET("/version", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"version": version,
		})
	})

	router.GET("/api-1", func(c *gin.Context) {
		c.JSON(200, gin.H{"Sucess": "Access Gramted For api-1"})
	})

	router.Run(":" + port)
}
