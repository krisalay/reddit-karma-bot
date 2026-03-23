// Package main is the entry point for the Reddit Karma Agent.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/krisalay/reddit-karma-bot/internal/bot"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file found, reading from environment")
	}

	required := []string{
		"REDDIT_SESSION_COOKIE",
		"GROQ_API_KEY", "TELEGRAM_BOT_TOKEN", "TELEGRAM_CHAT_ID",
	}
	for _, key := range required {
		if os.Getenv(key) == "" {
			fmt.Fprintf(os.Stderr, "error: required env var %s is not set\n", key)
			os.Exit(1)
		}
	}

	chatID, err := strconv.ParseInt(os.Getenv("TELEGRAM_CHAT_ID"), 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: TELEGRAM_CHAT_ID must be a valid int64: %v\n", err)
		os.Exit(1)
	}

	redditClient := reddit.NewClient(os.Getenv("REDDIT_SESSION_COOKIE"))

	b, err := bot.NewBot(os.Getenv("TELEGRAM_BOT_TOKEN"), chatID, redditClient, os.Getenv("GROQ_API_KEY"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating bot: %v\n", err)
		os.Exit(1)
	}

	b.Start()
}
