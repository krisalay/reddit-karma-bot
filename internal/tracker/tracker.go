// Package tracker records karma progress and computes summaries.
package tracker

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"
)

// KarmaGoal is the target karma score.
const KarmaGoal = 100

// KarmaStart is the starting karma score.
const KarmaStart = -5

// LogEntry is a single karma measurement.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Karma     int    `json:"karma"`
}

// ProgressSummary summarises karma progress.
type ProgressSummary struct {
	CurrentKarma  int
	Goal          int
	Remaining     int
	PercentDone   float64
	DailyDelta    int
	DaysElapsed   int
	DaysRemaining int
	NeededPerDay  float64
	OnTrack       bool
}

const logFile = "karma_log.json"

// RecordKarma appends a new entry to karma_log.json.
func RecordKarma(karma int) error {
	var entries []LogEntry

	data, err := os.ReadFile(logFile)
	if err == nil {
		if err2 := json.Unmarshal(data, &entries); err2 != nil {
			return fmt.Errorf("parse karma log: %w", err2)
		}
	}

	entries = append(entries, LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Karma:     karma,
	})

	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal karma log: %w", err)
	}
	return os.WriteFile(logFile, out, 0o644)
}

// GetProgressSummary computes a summary of karma progress.
func GetProgressSummary(karma int) (ProgressSummary, error) {
	data, err := os.ReadFile(logFile)
	if err != nil {
		return ProgressSummary{}, fmt.Errorf("read karma log: %w", err)
	}

	var entries []LogEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return ProgressSummary{}, fmt.Errorf("parse karma log: %w", err)
	}

	remaining := KarmaGoal - karma
	if remaining < 0 {
		remaining = 0
	}

	totalRange := float64(KarmaGoal - KarmaStart)
	gained := float64(karma - KarmaStart)
	percent := math.Min(100, (gained/totalRange)*100)

	dailyDelta := 0
	if len(entries) >= 2 {
		dailyDelta = karma - entries[len(entries)-2].Karma
	}

	daysElapsed := 0
	if len(entries) > 0 {
		first, err2 := time.Parse(time.RFC3339, entries[0].Timestamp)
		if err2 == nil {
			daysElapsed = int(time.Since(first).Hours() / 24)
		}
	}

	const maxDays = 7
	daysRemaining := maxDays - daysElapsed
	if daysRemaining < 1 {
		daysRemaining = 1
	}

	neededPerDay := float64(remaining) / float64(daysRemaining)
	onTrack := float64(dailyDelta) >= neededPerDay

	return ProgressSummary{
		CurrentKarma:  karma,
		Goal:          KarmaGoal,
		Remaining:     remaining,
		PercentDone:   percent,
		DailyDelta:    dailyDelta,
		DaysElapsed:   daysElapsed,
		DaysRemaining: daysRemaining,
		NeededPerDay:  neededPerDay,
		OnTrack:       onTrack,
	}, nil
}
