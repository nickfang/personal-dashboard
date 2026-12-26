package repository

import (
	"testing"
	"time"
)

func TestAddToHistory(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 39, 0, time.UTC)
	hourly := func(n int) []PressurePoint {
		points := make([]PressurePoint, n)
		for i := range points {
			points[i] = PressurePoint{TimeStamp: start.Add(time.Duration(i) * time.Hour), PressureMb: float64(1000 + i)}
		}
		return points
	}

	tests := []struct {
		name      string
		history   []PressurePoint
		at        time.Time
		wantLen   int
		wantFirst float64
	}{
		{"first reading", nil, start, 1, 1},
		{"next hour appends", hourly(3), start.Add(3 * time.Hour), 4, 1000},
		{"close in time but a new hour appends", hourly(1), start.Add(59*time.Minute + 30*time.Second), 2, 1000},
		{"same hour replaces", hourly(3), start.Add(2*time.Hour + 5*time.Minute), 3, 1000},
		{"full history drops the oldest", hourly(MaxHistoryPoints), start.Add(MaxHistoryPoints * time.Hour), MaxHistoryPoints, 1001},
		{"same hour in a full history drops nothing", hourly(MaxHistoryPoints), start.Add((MaxHistoryPoints-1)*time.Hour + time.Minute), MaxHistoryPoints, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addToHistory(tt.history, PressurePoint{TimeStamp: tt.at, PressureMb: 1})
			if len(got) != tt.wantLen {
				t.Fatalf("expected %d points, got %d", tt.wantLen, len(got))
			}
			if got[0].PressureMb != tt.wantFirst {
				t.Errorf("expected oldest reading %v, got %v", tt.wantFirst, got[0].PressureMb)
			}
			if newest := got[len(got)-1]; newest.PressureMb != 1 || !newest.TimeStamp.Equal(tt.at) {
				t.Errorf("expected the new reading last, got %+v", newest)
			}
		})
	}
}
