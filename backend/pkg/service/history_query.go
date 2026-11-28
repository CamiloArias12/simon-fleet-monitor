// Defaults and limits of history queries (pure).

package service

import (
	"fmt"
	"slices"
	"time"

	"simon-fleet-api/pkg/dto"
)

const (
	defaultHistoryRange = time.Hour
	maxHistoryRange     = 7 * 24 * time.Hour
	defaultHistoryLimit = 1000
	maxHistoryLimit     = 5000
)

var historySensors = []string{"gps", "fuel", "temperature"}

func NormalizeHistoryQuery(q dto.HistoryQuery, now time.Time) (dto.HistoryQuery, error) {
	if len(q.Sensors) == 0 {
		q.Sensors = historySensors
	}
	for _, s := range q.Sensors {
		if !slices.Contains(historySensors, s) {
			return dto.HistoryQuery{}, fmt.Errorf("%w: unknown sensor %q (use gps, fuel, temperature)", ErrInvalidQuery, s)
		}
	}

	if q.To.IsZero() {
		q.To = now
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-defaultHistoryRange)
	}
	switch {
	case !q.From.Before(q.To):
		return dto.HistoryQuery{}, fmt.Errorf("%w: from must be before to", ErrInvalidQuery)
	case q.To.Sub(q.From) > maxHistoryRange:
		return dto.HistoryQuery{}, fmt.Errorf("%w: range cannot exceed 7 days", ErrInvalidQuery)
	}

	switch {
	case q.Limit == 0:
		q.Limit = defaultHistoryLimit
	case q.Limit < 0 || q.Limit > maxHistoryLimit:
		return dto.HistoryQuery{}, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidQuery, maxHistoryLimit)
	}
	return q, nil
}
