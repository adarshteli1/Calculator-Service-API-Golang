package main

import (
	"Calculator/internal/routes"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const version = "1.0.0"

func main() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("No .env file found; using environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	router := gin.New()
	router.Use(gin.Logger())

	routes.StaticRoutes(router, version)

	fmt.Println("Starting Router")
	router.Run(":" + port)

}
