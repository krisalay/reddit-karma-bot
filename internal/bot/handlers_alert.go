package bot

import (
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/krisalay/reddit-karma-bot/internal/claude"
)

const alertThreshold = 7  // karma_potential must be >= this to trigger an alert
const minPostScore = 50   // skip posts below this raw score before calling Claude

// periodicScan runs silently, alerts only when high-value opportunities are found.
// Already-alerted post IDs are skipped to prevent duplicate notifications.
func (b *Bot) periodicScan() {
	log.Printf("[alert] periodic scan started at %s", time.Now().Format(time.RFC3339))

	var scored []scoredPost
	for _, sub := range subreddits {
		posts, err := b.reddit.FetchHotPosts(sub, 10)
		if err != nil {
			log.Printf("[alert] error fetching r/%s: %v", sub, err)
			continue
		}
		for _, p := range posts {
			if b.isEvaluated(p.ID) {
				continue // skip posts already evaluated this session
			}
			if p.Score < minPostScore {
				continue // skip low-score posts before calling Claude
			}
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
	if len(scored) > 3 {
		scored = scored[:3] // check only the top 3 to limit Claude API calls
	}

	var hotOpps []Opportunity
	for _, sp := range scored {
		b.markEvaluated(sp.post.ID) // dedup regardless of outcome
		result, err := claude.DraftComments(sp.post, b.apiKey, claude.ModelFast)
		if err != nil {
			log.Printf("[alert] draft error for post %s: %v", sp.post.ID, err)
			continue
		}
		if result.KarmaPotential >= alertThreshold {
			hotOpps = append(hotOpps, Opportunity{Post: sp.post, Result: result})
		}
	}

	if len(hotOpps) == 0 {
		log.Printf("[alert] no high-value opportunities found")
		return
	}

	b.store.SetOpportunities(b.allowedChatID, hotOpps)
	sendAlertSummary(b, hotOpps)
}

func sendAlertSummary(b *Bot, opps []Opportunity) {
	header := fmt.Sprintf("🚨 *%d high-value opportunit%s found!*\n\n",
		len(opps), pluralSuffix(len(opps)))
	send(b.api, b.allowedChatID, header)

	for i, opp := range opps {
		sendOpportunity(b.api, b.allowedChatID, i+1, opp.Post, opp.Result)
	}

	send(b.api, b.allowedChatID,
		fmt.Sprintf("Use /post 1 2 to select opportunity 1, draft 2 — then /confirm to post."))
}

func pluralSuffix(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

// isEvaluated returns true if this post has already been sent to Claude this session.
func (b *Bot) isEvaluated(postID string) bool {
	b.evalMu.Lock()
	defer b.evalMu.Unlock()
	return b.evaluatedPosts[postID]
}

// markEvaluated records a post so it is not re-evaluated in future scans.
func (b *Bot) markEvaluated(postID string) {
	b.evalMu.Lock()
	defer b.evalMu.Unlock()
	b.evaluatedPosts[postID] = true
}
