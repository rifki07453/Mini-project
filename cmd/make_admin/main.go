package main

import (
	"Rakamin_Mini_Project/internal/config"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/pkg/database"
	"fmt"
	"log"
)

func main() {
	cfg := config.LoadConfig()

	// Connect Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
	database.ConnectDB(dsn)

	// Update user to admin
	email := "john@example.com" // Hardcoded for simplicity
	var user entity.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		log.Fatal("User not found: ", err)
	}

	user.IsAdmin = true
	if err := database.DB.Save(&user).Error; err != nil {
		log.Fatal("Failed to update user: ", err)
	}

	fmt.Println("User promoted to admin successfully")
}
