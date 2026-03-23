package bot

import (
	"fmt"
	"log"
	"math"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
	"github.com/krisalay/reddit-karma-bot/internal/tracker"
)

// handleTrack fetches current karma, records it, and sends a progress report.
func handleTrack(api *tgbotapi.BotAPI, msg *tgbotapi.Message, redditClient *reddit.Client) {
	karma, err := redditClient.GetKarma()
	if err != nil {
		send(api, msg.Chat.ID, fmt.Sprintf("❌ Could not fetch karma: %v", err))
		return
	}
	log.Printf("[track] current karma: %d", karma)

	if err := tracker.RecordKarma(karma); err != nil {
		log.Printf("[track] record error: %v", err)
	}

	summary, err := tracker.GetProgressSummary(karma)
	if err != nil {
		send(api, msg.Chat.ID, fmt.Sprintf("❌ Could not compute summary: %v", err))
		return
	}

	bar := progressBar(summary.PercentDone)
	deltaStr := fmt.Sprintf("+%d", summary.DailyDelta)
	if summary.DailyDelta < 0 {
		deltaStr = fmt.Sprintf("%d", summary.DailyDelta)
	}

	status := "✅ On track"
	if !summary.OnTrack {
		status = "⚠️ Behind schedule"
	}

	text := fmt.Sprintf(
		"📊 Karma Progress — Day %d/7\n\nCurrent:  %d  (started at %d)\nGoal:     %d\nRemaining: %d\n\n[%s] %.1f%%\n\n%s since last check\nNeed ~%.0f/day to finish on time\nStatus: %s",
		summary.DaysElapsed+1, summary.CurrentKarma, tracker.KarmaStart,
		summary.Goal, summary.Remaining,
		bar, summary.PercentDone,
		deltaStr, math.Ceil(summary.NeededPerDay), status,
	)
	send(api, msg.Chat.ID, text)
}

func progressBar(percent float64) string {
	const total = 20
	filled := int(percent / 100 * total)
	if filled > total {
		filled = total
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", total-filled)
}
