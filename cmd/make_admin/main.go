package main

import (
	"Rakamin_Mini_Project/internal/config"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/pkg/database"
	"fmt"
	"log"
	"os"
)

func main() {
	cfg := config.LoadConfig()

	// Connect to database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
	database.ConnectDB(dsn)

	// Promote user to admin
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/make_admin/main.go <email>")
	}
	email := os.Args[1]

	var user entity.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		log.Fatal("User not found: ", err)
	}

	user.IsAdmin = true
	if err := database.DB.Save(&user).Error; err != nil {
		log.Fatal("Failed to update user: ", err)
	}

	fmt.Printf("User %s promoted to admin successfully\n", email)
}
