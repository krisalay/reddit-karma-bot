// Package bot implements the Telegram bot and session management.
package bot

import (
	"sync"
	"time"

	"github.com/krisalay/reddit-karma-bot/internal/claude"
	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

// Opportunity pairs a Reddit post with its AI-generated draft results.
type Opportunity struct {
	Post   reddit.Post
	Result claude.DraftResult
}

// PendingPost stores the selected opportunity and draft index awaiting confirmation.
type PendingPost struct {
	Opportunity Opportunity
	DraftIndex  int
}

// Session holds the in-memory state for one Telegram chat.
type Session struct {
	Opportunities []Opportunity
	Pending       *PendingPost
	CreatedAt     time.Time
}

// Store is a thread-safe in-memory session store.
type Store struct {
	mu       sync.Mutex
	sessions map[int64]*Session
}

// NewStore creates a new Store.
func NewStore() *Store {
	return &Store{sessions: make(map[int64]*Session)}
}

// SetOpportunities replaces all opportunities for a chat, resetting the session timer.
func (s *Store) SetOpportunities(chatID int64, opps []Opportunity) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[chatID]
	if !ok {
		sess = &Session{}
		s.sessions[chatID] = sess
	}
	sess.Opportunities = opps
	sess.CreatedAt = time.Now()
}

// GetOpportunities returns the opportunities for a chat; false if expired or missing.
func (s *Store) GetOpportunities(chatID int64) ([]Opportunity, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[chatID]
	if !ok || time.Since(sess.CreatedAt) > 30*time.Minute {
		return nil, false
	}
	return sess.Opportunities, true
}

// SetPending stores a pending post for confirmation.
func (s *Store) SetPending(chatID int64, p PendingPost) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[chatID]; !ok {
		s.sessions[chatID] = &Session{CreatedAt: time.Now()}
	}
	s.sessions[chatID].Pending = &p
}

// GetPending returns the pending post for a chat, if any.
func (s *Store) GetPending(chatID int64) (*PendingPost, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[chatID]
	if !ok || sess.Pending == nil {
		return nil, false
	}
	return sess.Pending, true
}

// ClearPending removes the pending post for a chat.
func (s *Store) ClearPending(chatID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[chatID]; ok {
		sess.Pending = nil
	}
}
