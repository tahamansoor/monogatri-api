package main

import (
	"fmt"
	"log"
	"monogatari/database"
	"monogatari/users"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting Server....")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := database.Init()

	if err != nil {
		fmt.Println(err)
		panic("failed to migrate database")
	}

	router := gin.Default()

	users.InitRouter(router, db)

	router.Use(gin.Logger())

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.Run(os.Getenv("BASE_URL"))
}
