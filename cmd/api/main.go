package main

import (
	"log"
	"os"
	"time"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/database"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/handlers"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/middleware"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/repositories"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/services"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/token"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("could not load .env file: ", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is not set")
	}

	db, err := database.Connect("garage.db")
	if err != nil {
		log.Fatal("could not connect to database: ", err)
	}
	log.Println("database connected")

	tokenManager := token.NewManager(jwtSecret, 24*time.Hour)

	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService, tokenManager)

	carRepo := repositories.NewCarRepository(db)
	carService := services.NewCarService(carRepo)
	carHandler := handlers.NewCarHandler(carService)

	modRepo := repositories.NewModificationRepository(db)
	modService := services.NewModificationService(modRepo, carService)
	modHandler := handlers.NewModificationHandler(modService)

	meetRepo := repositories.NewMeetRepository(db)
	regRepo := repositories.NewRegistrationRepository(db)
	meetService := services.NewMeetService(meetRepo, regRepo, carService)
	meetHandler := handlers.NewMeetHandler(meetService)

	likeRepo := repositories.NewLikeRepository(db)
	likeService := services.NewLikeService(likeRepo, carService)
	likeHandler := handlers.NewLikeHandler(likeService)

	r := gin.Default()

	r.GET("/ping", handlers.Ping)
	r.GET("/health", handlers.Health)

	api := r.Group("/api")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/cars/:id", carHandler.Get)
	api.GET("/meets/:id", meetHandler.Get)
	api.GET("/cars/:id/likes", likeHandler.Count)

	protected := api.Group("")
	protected.Use(middleware.AuthRequired(tokenManager))
	protected.GET("/me", handlers.Me)

	protected.POST("/cars", carHandler.Create)
	protected.PUT("/cars/:id", carHandler.Update)
	protected.DELETE("/cars/:id", carHandler.Delete)

	protected.POST("/cars/:id/modifications", modHandler.Create)
	protected.PUT("/modifications/:id", modHandler.Update)
	protected.DELETE("/modifications/:id", modHandler.Delete)

	protected.POST("/meets", meetHandler.Create)
	protected.PUT("/meets/:id", meetHandler.Update)
	protected.DELETE("/meets/:id", meetHandler.Delete)
	protected.POST("/meets/:id/register", meetHandler.Register)
	protected.DELETE("/meets/:id/register", meetHandler.Withdraw)
	protected.GET("/meets/:id/registrations", meetHandler.ListRegistrations)
	protected.PATCH("/registrations/:id/approve", meetHandler.Approve)
	protected.PATCH("/registrations/:id/reject", meetHandler.Reject)

	protected.POST("/cars/:id/like", likeHandler.Like)
	protected.DELETE("/cars/:id/like", likeHandler.Unlike)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
