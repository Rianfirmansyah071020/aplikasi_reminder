package main

import (
	"log"
	"manajemen_message/app"
	"manajemen_message/config"
	"manajemen_message/database"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	if err := config.ValidateSecurityConfig(); err != nil {
		log.Fatal(err)
	}
	db := database.ConnectDB()
	fiberApp := app.Bootstrap(db)
	port := config.Env("APP_PORT", "8000")
	log.Fatal(fiberApp.Listen(":" + port))
}
