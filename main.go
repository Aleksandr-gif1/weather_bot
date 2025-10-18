package main

import (
	"context"
	"log"
	"os"

	clients "github.com/Aleksandr-gif1/feedback-bot/clients/openweather"
	"github.com/Aleksandr-gif1/feedback-bot/handler"
	"github.com/Aleksandr-gif1/feedback-bot/repo"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conn, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Update to connect database %w\n", err)
		os.Exit(1)
	}
	err = conn.Ping(context.Background())
	if err != nil {
		log.Fatal("Error ping db")
	}

	conn.QueryRow(context.Background(), "select id from user")

	bot, err := tgbotapi.NewBotAPI(os.Getenv("TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = false

	log.Printf("Authorized on account %s", bot.Self.UserName)

	owClient := clients.New(os.Getenv("KEY"))

	userRepo := repo.New(conn)

	botHeandler := handler.New(bot, owClient, &userRepo)

	botHeandler.Start()
}
