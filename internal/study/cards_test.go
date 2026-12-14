package study

import (
	"database/sql"
	"math"
	"testing"
	"time"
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
			name:            "good branch with rounding",
			start:           Card{Interval: 3, EaseFactor: 2.5, RepetitionsCount: 3},
			rating:          Good,
			wantInterval:    8,
			wantEaseFactor:  2.5,
			wantRepetitions: 4,
		},
		{
			name:            "good with interval 1 and min ease",
			start:           Card{Interval: 1, EaseFactor: 1.3, RepetitionsCount: 3},
			rating:          Good,
			wantInterval:    2,
			wantEaseFactor:  1.3,
			wantRepetitions: 4,
		},
		{
			name:            "good with interval 1 and higher ease",
			start:           Card{Interval: 1, EaseFactor: 2.5, RepetitionsCount: 3},
			rating:          Good,
			wantInterval:    3,
			wantEaseFactor:  2.5,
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
			c := tt.start
			c.EvaluateCard(tt.rating)

			if c.Interval != tt.wantInterval {
				t.Errorf("Interval = %d, want %d", c.Interval, tt.wantInterval)
			}
			if !floatsEqual(c.EaseFactor, tt.wantEaseFactor) {
				t.Errorf("EaseFactor = %v, want %v", c.EaseFactor, tt.wantEaseFactor)
			}

			if c.RepetitionsCount != tt.wantRepetitions {
				t.Errorf("RepetitionsCount = %d, want %d", c.RepetitionsCount, tt.wantRepetitions)
			}

			if !c.LastReviewedAt.Valid {
				t.Errorf("LastReviewedAt.Valid = %t, want %t", c.LastReviewedAt.Valid, true)
			}
		})
	}
}

func TestEvaluateMastery(t *testing.T) {
	tests := []struct {
		name   string
		start  Card
		rating Rating

		wantStage          MasteryStage
		wantTempo          int32
		wantMasteredTempo  int32
		wantChallengeAgain int32
		wantStatsReset     bool // true: interval 1, ease 2.5, reps 0. false: unchanged from start
		wantTimerReset     bool // true: timer set to ~now. false: unchanged from start
	}{
		{
			name: "Again on Challenge with low Again Count",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Challenge,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     0,
			},
			rating:             Again,
			wantStage:          Challenge,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 1,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Again on Challenge with high Again Count",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Challenge,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     2,
			},
			rating:             Again,
			wantStage:          Challenge,
			wantTempo:          88,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     true,
			wantTimerReset:     false,
		},
		{
			name: "Hard on Challenge",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Challenge,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     2,
			},
			rating:             Hard,
			wantStage:          Challenge,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 2,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Good on Challenge",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Challenge,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     2,
			},
			rating:             Good,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Easy on Challenge",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Challenge,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     2,
			},
			rating:             Easy,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Again on Playable",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(1),
				ChallengeAgainCount:     0,
			},
			rating:             Again,
			wantStage:          Challenge,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Hard on Playable before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(7),
				ChallengeAgainCount:     0,
			},
			rating:             Hard,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Hard on Playable after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(9),
				ChallengeAgainCount:     0,
			},
			rating:             Hard,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Good on Playable before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(7),
				ChallengeAgainCount:     0,
			},
			rating:             Good,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Good on Playable after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(9),
				ChallengeAgainCount:     0,
			},
			rating:             Good,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Easy on Playable before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(7),
				ChallengeAgainCount:     0,
			},
			rating:             Easy,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Easy on Playable after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: hoursAgo(9),
				ChallengeAgainCount:     0,
			},
			rating:             Easy,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Good on Playable without timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: sql.NullTime{},
				ChallengeAgainCount:     0,
			},
			rating:             Good,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Again on Playable without timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Playable,
				MasteryStageTimeStarted: sql.NullTime{},
				ChallengeAgainCount:     0,
			},
			rating:             Again,
			wantStage:          Challenge,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Again on Retained",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(9),
				ChallengeAgainCount:     0,
			},
			rating:             Again,
			wantStage:          Playable,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Hard on Retained before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(18),
				ChallengeAgainCount:     0,
			},
			rating:             Hard,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Hard on Retained after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(21),
				ChallengeAgainCount:     0,
			},
			rating:             Hard,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     true,
		},
		{
			name: "Good on Retained before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(18),
				ChallengeAgainCount:     0,
			},
			rating:             Good,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Good on Retained after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(21),
				ChallengeAgainCount:     0,
			},
			rating:             Good,
			wantStage:          Challenge,
			wantTempo:          95,
			wantMasteredTempo:  90,
			wantChallengeAgain: 0,
			wantStatsReset:     true,
			wantTimerReset:     true,
		},
		{
			name: "Easy on Retained before timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(18),
				ChallengeAgainCount:     0,
			},
			rating:             Easy,
			wantStage:          Retained,
			wantTempo:          90,
			wantMasteredTempo:  85,
			wantChallengeAgain: 0,
			wantStatsReset:     false,
			wantTimerReset:     false,
		},
		{
			name: "Easy on Retained after timer",
			start: Card{
				Interval:                50,
				EaseFactor:              3.0,
				RepetitionsCount:        3,
				Tempo:                   90,
				MasteredTempo:           85,
				MasteryStage:            Retained,
				MasteryStageTimeStarted: hoursAgo(21),
				ChallengeAgainCount:     0,
			},
			rating:             Easy,
			wantStage:          Challenge,
			wantTempo:          95,
			wantMasteredTempo:  90,
			wantChallengeAgain: 0,
			wantStatsReset:     true,
			wantTimerReset:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.start
			c.EvaluateMastery(tt.rating)

			if c.MasteryStage != tt.wantStage {
				t.Errorf("MasteryStage = %v, want %v", c.MasteryStage, tt.wantStage)
			}

			if c.Tempo != tt.wantTempo {
				t.Errorf("Tempo = %d, want %d", c.Tempo, tt.wantTempo)
			}

			if c.MasteredTempo != tt.wantMasteredTempo {
				t.Errorf("MasteredTempo = %d, want %d", c.MasteredTempo, tt.wantMasteredTempo)
			}
			// check ChallengeAgainCount
			if c.ChallengeAgainCount != tt.wantChallengeAgain {
				t.Errorf("ChallengeAgainCount = %d, want %d", c.ChallengeAgainCount, tt.wantChallengeAgain)
			}

			// check stats
			// expected stats: reset values, or unchanged from start
			wantInterval, wantEase, wantReps := tt.start.Interval, tt.start.EaseFactor, tt.start.RepetitionsCount
			if tt.wantStatsReset {
				wantInterval, wantEase, wantReps = 1, 2.5, 0
			}

			if c.Interval != wantInterval {
				t.Errorf("Interval = %d, want %d", c.Interval, wantInterval)
			}
			if !floatsEqual(c.EaseFactor, wantEase) {
				t.Errorf("EaseFactor = %v, want %v", c.EaseFactor, wantEase)
			}
			if c.RepetitionsCount != wantReps {
				t.Errorf("RepetitionsCount = %d, want %d", c.RepetitionsCount, wantReps)
			}

			// check timer
			got, start := c.MasteryStageTimeStarted, tt.start.MasteryStageTimeStarted
			if tt.wantTimerReset {
				if !got.Valid || time.Since(got.Time) > time.Minute {
					t.Errorf("timer not reset: %+v", got)
				}
			} else if got.Valid != start.Valid || !got.Time.Equal(start.Time) {
				t.Errorf("timer changed: got %+v, want %+v", got, start)
			}
		})
	}
}

// hoursAgo builds a valid timestamp h hours in the past.
func hoursAgo(h int) sql.NullTime {
	return sql.NullTime{Time: time.Now().Add(-time.Duration(h) * time.Hour), Valid: true}
}

func floatsEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
