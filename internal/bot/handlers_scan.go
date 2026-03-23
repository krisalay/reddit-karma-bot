package bot

import (
	"fmt"
	"log"
	"sort"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/krisalay/reddit-karma-bot/internal/claude"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

var subreddits = []string{
	"learnprogramming", "webdev", "Python", "javascript",
	"cscareerquestions", "programming", "devops", "ExperiencedDevs",
}

type scoredPost struct {
	post  reddit.Post
	score float64
}

// handleScan fetches hot posts, scores them, drafts comments, and sends a summary.
func handleScan(api *tgbotapi.BotAPI, msg *tgbotapi.Message, redditClient *reddit.Client, store *Store, apiKey string) {
	send(api, msg.Chat.ID, "🔍 Scanning subreddits...")
	log.Printf("[scan] started for chat %d", msg.Chat.ID)

	var scored []scoredPost
	for _, sub := range subreddits {
		posts, err := redditClient.FetchHotPosts(sub, 10)
		if err != nil {
			log.Printf("[scan] error fetching r/%s: %v", sub, err)
			continue
		}
		for _, p := range posts {
			ageHours := time.Since(time.Unix(int64(p.CreatedUTC), 0)).Hours()
			penalty := 0.0
			if ageHours > 6 {
				penalty = 0.1 * (ageHours - 6)
			}
			s := float64(p.Score)/float64(p.NumComments+1) - penalty
			scored = append(scored, scoredPost{post: p, score: s})
		}
	}

	sort.Slice(scored, func(i, j int) bool { return scored[i].score > scored[j].score })
	if len(scored) > 5 {
		scored = scored[:5]
	}

	var opps []Opportunity
	for i, sp := range scored {
		send(api, msg.Chat.ID, fmt.Sprintf("✍️ Drafting for post %d...", i+1))
		log.Printf("[scan] drafting for post %d: %s", i+1, sp.post.Title)

		result, err := claude.DraftComments(sp.post, apiKey, "")
		if err != nil {
			log.Printf("[scan] draft error for post %d: %v", i+1, err)
			continue
		}
		opps = append(opps, Opportunity{Post: sp.post, Result: result})
		sendOpportunity(api, msg.Chat.ID, i+1, sp.post, result)
	}

	store.SetOpportunities(msg.Chat.ID, opps)
	log.Printf("[scan] completed, stored %d opportunities", len(opps))
}

func sendOpportunity(api *tgbotapi.BotAPI, chatID int64, idx int, post reddit.Post, result claude.DraftResult) {
	var drafts string
	nums := []string{"1️⃣", "2️⃣", "3️⃣"}
	for i, c := range result.Comments {
		if i < 3 {
			preview := c.Text
			if len(preview) > 60 {
				preview = preview[:60] + "..."
			}
			drafts += fmt.Sprintf("%s [%s] %s\n", nums[i], c.Tone, preview)
		}
	}

	text := fmt.Sprintf(
		"🎯 [%d/10] Opportunity %d — r/%s\n*%s*\nScore: %d | Comments: %d\n%s\n\nStrategy: %s\n\n%s\nReply /post %d 2 to post draft 2 for this opportunity.",
		result.KarmaPotential, idx, post.Subreddit, post.Title,
		post.Score, post.NumComments, post.URL,
		result.Strategy, drafts, idx,
	)
	send(api, chatID, text)
}
