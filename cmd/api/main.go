package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/database"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/handlers"
)

func main() {
	_, err := database.Connect("garage.db")
	if err != nil {
		log.Fatal("could not connect to database: ", err)
	}
	log.Println("database connected")

	r := gin.Default()

	r.GET("/ping", handlers.Ping)
	r.GET("/health", handlers.Health)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
