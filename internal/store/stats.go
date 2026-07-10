package store

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/carloslimasis/skald/internal/model"
)

// Stats computes aggregate metrics across all entries, including week-based
// activity streaks.
func (s *Store) Stats(ctx context.Context) (model.Stats, error) {
	stats := model.Stats{
		ByCategory: make(map[model.Category]int),
		ByProject:  make(map[string]int),
		ByMonth:    make(map[string]int),
	}

	rows, err := s.db.QueryContext(ctx, `SELECT category, project, occurred_at FROM entries`)
	if err != nil {
		return stats, fmt.Errorf("store: stats query: %w", err)
	}
	defer rows.Close()

	var (
		first, last time.Time
		weekStarts  = make(map[int64]struct{})
	)
	for rows.Next() {
		var category, project, occurred string
		if err := rows.Scan(&category, &project, &occurred); err != nil {
			return stats, err
		}
		t, err := parseTime(occurred)
		if err != nil {
			return stats, fmt.Errorf("store: stats parse time: %w", err)
		}

		stats.Total++
		stats.ByCategory[model.Category(category)]++
		if project != "" {
			stats.ByProject[project]++
		}
		stats.ByMonth[t.UTC().Format("2006-01")]++

		if first.IsZero() || t.Before(first) {
			first = t
		}
		if last.IsZero() || t.After(last) {
			last = t
		}
		weekStarts[weekStart(t).Unix()] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return stats, err
	}

	if stats.Total == 0 {
		return stats, nil
	}

	firstCopy, lastCopy := first, last
	stats.FirstEntry = &firstCopy
	stats.LastEntry = &lastCopy

	stats.CurrentStreak = currentStreak(weekStarts, s.now())
	stats.LongestStreak = longestStreak(weekStarts)
	return stats, nil
}

// weekStart returns midnight UTC on the Monday of t's ISO week. Consecutive
// weeks are then exactly 7*24h apart, sidestepping ISO year/week arithmetic.
func weekStart(t time.Time) time.Time {
	t = t.UTC()
	wd := int(t.Weekday()) // Sunday = 0
	if wd == 0 {
		wd = 7
	}
	monday := t.AddDate(0, 0, -(wd - 1))
	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
}

const weekSeconds = int64(7 * 24 * 60 * 60)

// currentStreak counts consecutive weeks with activity ending at now's week.
// It returns 0 if the current week has no entry.
func currentStreak(weekStarts map[int64]struct{}, now time.Time) int {
	cur := weekStart(now).Unix()
	streak := 0
	for {
		if _, ok := weekStarts[cur]; !ok {
			break
		}
		streak++
		cur -= weekSeconds
	}
	return streak
}

// longestStreak returns the longest run of consecutive weeks with activity.
func longestStreak(weekStarts map[int64]struct{}) int {
	if len(weekStarts) == 0 {
		return 0
	}
	starts := make([]int64, 0, len(weekStarts))
	for w := range weekStarts {
		starts = append(starts, w)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })

	longest, run := 1, 1
	for i := 1; i < len(starts); i++ {
		if starts[i]-starts[i-1] == weekSeconds {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
	}
	return longest
}
