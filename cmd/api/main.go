package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/database"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/handlers"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/repositories"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
)

func main() {
	db, err := database.Connect("garage.db")
	if err != nil {
		log.Fatal("could not connect to database: ", err)
	}
	log.Println("database connected")

	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()

	r.GET("/ping", handlers.Ping)
	r.GET("/health", handlers.Health)

	api := r.Group("/api")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
