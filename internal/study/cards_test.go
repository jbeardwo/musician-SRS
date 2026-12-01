package study

import (
	"math"
	"testing"
)

func TestEvaluateCard(t *testing.T) {
	tests := []struct {
		name   string
		start  Card   // card state before the rating
		rating Rating // Again, Hard, Good, Easy

		wantInterval    int32
		wantEaseFactor  float64
		wantRepetitions int32
	}{
		{
			name:            "again with normal ease",
			start:           Card{Interval: 50, EaseFactor: 3.0, RepetitionsCount: 3},
			rating:          Again,
			wantInterval:    1,
			wantEaseFactor:  2.8,
			wantRepetitions: 3,
		},
		{
			name:            "again hitting ease floor",
			start:           Card{Interval: 50, EaseFactor: 1.4, RepetitionsCount: 3},
			rating:          Again,
			wantInterval:    1,
			wantEaseFactor:  1.3,
			wantRepetitions: 3,
		},
		{
			name:            "hard with normal ease",
			start:           Card{Interval: 50, EaseFactor: 3.0, RepetitionsCount: 3},
			rating:          Hard,
			wantInterval:    60,
			wantEaseFactor:  2.85,
			wantRepetitions: 4,
		},
		{
			name:            "hard hitting ease floor",
			start:           Card{Interval: 50, EaseFactor: 1.4, RepetitionsCount: 3},
			rating:          Hard,
			wantInterval:    60,
			wantEaseFactor:  1.3,
			wantRepetitions: 4,
		},
		{
			name:            "good branch",
			start:           Card{Interval: 50, EaseFactor: 3.0, RepetitionsCount: 3},
			rating:          Good,
			wantInterval:    150,
			wantEaseFactor:  3.0,
			wantRepetitions: 4,
		},
		{
			name:            "easy branch",
			start:           Card{Interval: 50, EaseFactor: 3.0, RepetitionsCount: 3},
			rating:          Easy,
			wantInterval:    195,
			wantEaseFactor:  3.15,
			wantRepetitions: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.start // copy, so each case starts fresh
			c.EvaluateCard(tt.rating)

			// check Interval
			if c.Interval != tt.wantInterval {
				t.Errorf("Interval = %d, want %d", c.Interval, tt.wantInterval)
			}
			// check EaseFactor (floats: compare with a tolerance, not ==)
			if !floatsEqual(c.EaseFactor, tt.wantEaseFactor) {
				t.Errorf("EaseFactor = %v, want %v", c.EaseFactor, tt.wantEaseFactor)
			}

			// check RepetitionsCount
			if c.RepetitionsCount != tt.wantRepetitions {
				t.Errorf("RepetitionsCount = %d, want %d", c.RepetitionsCount, tt.wantRepetitions)
			}

			// check LastReviewedAt.Valid is true
			// (don't compare the exact time; time.Now() is called inside)
			if !c.LastReviewedAt.Valid {
				t.Errorf("LastReviewedAt.Valid = %t, want %t", c.LastReviewedAt.Valid, true)
			}
		})
	}
}

// small helper for float comparisons
func floatsEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
