package bot

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

func send(api *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeMarkdown
	if _, err := api.Send(msg); err != nil {
		log.Printf("[send] %v", err)
	}
}

// handleHelp sends the command reference.
func handleHelp(api *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	text := "*Reddit Karma Agent Commands*\n\n" +
		"/scan — find top 5 comment opportunities with AI-drafted replies\n" +
		"/post N D — post opportunity N, draft D (e.g. /post 1 2)\n" +
		"/confirm — confirm and post the selected comment to Reddit\n" +
		"/cancel — cancel the pending post\n" +
		"/track — show karma progress toward the 100 goal"
	send(api, msg.Chat.ID, text)
}

// handlePost selects an opportunity + draft and stores it as pending.
func handlePost(api *tgbotapi.BotAPI, msg *tgbotapi.Message, store *Store) {
	parts := strings.Fields(msg.CommandArguments())
	if len(parts) != 2 {
		send(api, msg.Chat.ID, "Usage: /post N D  (e.g. /post 1 2)")
		return
	}
	n, err1 := strconv.Atoi(parts[0])
	d, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || n < 1 || n > 5 || d < 1 || d > 3 {
		send(api, msg.Chat.ID, "N must be 1-5 and D must be 1-3.")
		return
	}

	opps, ok := store.GetOpportunities(msg.Chat.ID)
	if !ok || len(opps) < n {
		send(api, msg.Chat.ID, "Session expired. Please /scan again.")
		return
	}

	opp := opps[n-1]
	if d-1 >= len(opp.Result.Comments) {
		send(api, msg.Chat.ID, fmt.Sprintf("Draft %d not available for this opportunity.", d))
		return
	}

	store.SetPending(msg.Chat.ID, PendingPost{Opportunity: opp, DraftIndex: d - 1})

	draft := opp.Result.Comments[d-1]
	text := fmt.Sprintf("📝 Ready to post to r/%s:\n\n\"%s\"\n\nReply /confirm to post or /cancel to abort.",
		opp.Post.Subreddit, draft.Text)
	send(api, msg.Chat.ID, text)
}

// handleConfirm posts the pending comment to Reddit.
func handleConfirm(api *tgbotapi.BotAPI, msg *tgbotapi.Message, redditClient *reddit.Client, store *Store) {
	pending, ok := store.GetPending(msg.Chat.ID)
	if !ok {
		send(api, msg.Chat.ID, "Nothing pending. Use /post N D first.")
		return
	}

	draft := pending.Opportunity.Result.Comments[pending.DraftIndex]
	post := pending.Opportunity.Post

	log.Printf("[confirm] waiting 2s before posting to r/%s", post.Subreddit)
	time.Sleep(2 * time.Second)

	commentID, err := redditClient.PostComment(post.ID, draft.Text)
	if err != nil {
		send(api, msg.Chat.ID, fmt.Sprintf("❌ Error posting comment: %v", err))
		return
	}

	if err := appendPostLog(post, draft.Text, commentID); err != nil {
		log.Printf("[confirm] log error: %v", err)
	}

	store.ClearPending(msg.Chat.ID)
	url := fmt.Sprintf("https://reddit.com/r/%s/comments/%s/", post.Subreddit, post.ID)
	send(api, msg.Chat.ID, fmt.Sprintf("✅ Posted! %s", url))
	log.Printf("[confirm] posted comment %s on post %s", commentID, post.ID)
}

// handleCancel cancels a pending post.
func handleCancel(api *tgbotapi.BotAPI, msg *tgbotapi.Message, store *Store) {
	store.ClearPending(msg.Chat.ID)
	send(api, msg.Chat.ID, "❌ Cancelled.")
}

type postLogEntry struct {
	Timestamp       string `json:"timestamp"`
	Subreddit       string `json:"subreddit"`
	PostID          string `json:"post_id"`
	PostTitle       string `json:"post_title"`
	CommentText     string `json:"comment_text"`
	RedditCommentID string `json:"reddit_comment_id"`
}

func appendPostLog(post reddit.Post, commentText, commentID string) error {
	var entries []postLogEntry
	if data, err := os.ReadFile("posts_log.json"); err == nil {
		_ = json.Unmarshal(data, &entries)
	}
	entries = append(entries, postLogEntry{
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
		Subreddit:       post.Subreddit,
		PostID:          post.ID,
		PostTitle:       post.Title,
		CommentText:     commentText,
		RedditCommentID: commentID,
	})
	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("posts_log.json", out, 0o644)
}
