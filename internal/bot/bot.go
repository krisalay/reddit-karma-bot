package bot

import (
	"fmt"
	"log"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

// Bot is the Telegram bot that orchestrates all commands.
type Bot struct {
	api           *tgbotapi.BotAPI
	reddit        *reddit.Client
	store         *Store
	apiKey        string
	allowedChatID int64
	evaluatedPosts map[string]bool
	evalMu         sync.Mutex
}

// NewBot creates a new Bot and verifies the Telegram token.
func NewBot(token string, allowedChatID int64, redditClient *reddit.Client, apiKey string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("init telegram bot: %w", err)
	}
	log.Printf("[bot] authorised as %s", api.Self.UserName)
	return &Bot{
		api:           api,
		reddit:        redditClient,
		store:         NewStore(),
		apiKey:        apiKey,
		allowedChatID: allowedChatID,
		evaluatedPosts: make(map[string]bool),
	}, nil
}

// Start runs the cron scheduler and Telegram polling loop.
func (b *Bot) Start() {
	c := cron.New()
	if _, err := c.AddFunc("30 2 * * *", b.SendDailyBriefing); err != nil {
		log.Printf("[bot] cron daily briefing error: %v", err)
	}
	if _, err := c.AddFunc("0 * * * *", b.periodicScan); err != nil {
		log.Printf("[bot] cron alert scan error: %v", err)
	}
	c.Start()

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	log.Printf("[bot] polling for updates")
	for update := range updates {
		if update.Message == nil {
			continue
		}
		msg := update.Message
		if msg.Chat.ID != b.allowedChatID {
			continue
		}
		log.Printf("[bot] command=%s from=%d", msg.Command(), msg.Chat.ID)
		b.route(msg)
	}
}

func (b *Bot) route(msg *tgbotapi.Message) {
	switch msg.Command() {
	case "help", "":
		handleHelp(b.api, msg)
	case "scan":
		handleScan(b.api, msg, b.reddit, b.store, b.apiKey)
	case "post":
		handlePost(b.api, msg, b.store)
	case "confirm":
		handleConfirm(b.api, msg, b.reddit, b.store)
	case "cancel":
		handleCancel(b.api, msg, b.store)
	case "track":
		handleTrack(b.api, msg, b.reddit)
	default:
		send(b.api, msg.Chat.ID, "Unknown command. Type /help.")
	}
}

// SendDailyBriefing runs scan + track for the configured chat.
func (b *Bot) SendDailyBriefing() {
	log.Printf("[briefing] sending daily briefing at %s", time.Now().Format(time.RFC3339))
	synthetic := &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: b.allowedChatID}}
	handleScan(b.api, synthetic, b.reddit, b.store, b.apiKey)
	handleTrack(b.api, synthetic, b.reddit)
}
