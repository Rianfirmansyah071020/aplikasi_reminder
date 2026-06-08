package main

import (
	"context"
	"log"
	"manajemen_message/config"
	"manajemen_message/database"
	"manajemen_message/repository"
	"manajemen_message/service"
	"manajemen_message/worker"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	if err := config.ValidateSecurityConfig(); err != nil {
		log.Fatal(err)
	}
	db := database.ConnectDB()
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	hub := service.NewEventHub()
	worker.NewReminderWorker(
		repository.NewReminderRepository(db),
		repository.NewJenisAplikasiRepository(db),
		repository.NewSettingRepository(db),
		repository.NewSubscriptionRepository(db),
		hub,
	).Start(ctx)
}
