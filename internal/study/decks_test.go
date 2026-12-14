package study

import (
	"container/heap"
	"testing"
)

func TestGetNextCard(t *testing.T) {
	tests := []struct {
		name string

		totalReviews int32
		cards        []Card
		newCards     []Card

		wantFront     string
		wantErr       bool
		wantCardsLeft int
		wantNewLeft   int
	}{
		{
			name:          "only new cards",
			totalReviews:  0,
			newCards:      []Card{{FrontContent: "A"}, {FrontContent: "B"}},
			wantFront:     "A",
			wantCardsLeft: 0,
			wantNewLeft:   1,
		},
		{
			name:         "no cards",
			totalReviews: 0,
			newCards:     []Card{},
			wantErr:      true,
		},
		{
			name:          "due heap card beats new cards",
			totalReviews:  5,
			cards:         []Card{{FrontContent: "A", Target: 5}},
			newCards:      []Card{{FrontContent: "B"}},
			wantFront:     "A",
			wantCardsLeft: 0,
			wantNewLeft:   1,
		},
		{
			name:          "new card beats heap card when not due",
			totalReviews:  5,
			cards:         []Card{{FrontContent: "A", Target: 7}},
			newCards:      []Card{{FrontContent: "B"}},
			wantFront:     "B",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:          "heap cards with no new returns smaller target",
			totalReviews:  5,
			cards:         []Card{{FrontContent: "B", Target: 9}, {FrontContent: "A", Target: 7}},
			newCards:      []Card{},
			wantFront:     "A",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:          "heap cards with both due returns smaller target",
			totalReviews:  10,
			cards:         []Card{{FrontContent: "B", Target: 9}, {FrontContent: "A", Target: 7}},
			newCards:      []Card{},
			wantFront:     "A",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:         "same target, return least recently reviewed",
			totalReviews: 7,
			cards: []Card{
				{FrontContent: "A", Target: 7, LastReviewedAt: hoursAgo(1)},
				{FrontContent: "B", Target: 7, LastReviewedAt: hoursAgo(3)},
			},
			newCards:      []Card{},
			wantFront:     "B",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:         "same target with one never reviewed",
			totalReviews: 7,
			cards: []Card{
				{FrontContent: "B", Target: 7, LastReviewedAt: hoursAgo(3)},
				{FrontContent: "A", Target: 7},
			},
			newCards:      []Card{},
			wantFront:     "A",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:         "just reviewed gets skipped",
			totalReviews: 5,
			cards: []Card{
				{FrontContent: "B", Target: 7},
				{FrontContent: "A", Target: 6, LastReviewedNum: 5, LastReviewedAt: hoursAgo(1)},
			},
			newCards:      []Card{},
			wantFront:     "B",
			wantCardsLeft: 1,
			wantNewLeft:   0,
		},
		{
			name:         "just reviewed is only card",
			totalReviews: 5,
			cards: []Card{
				{FrontContent: "A", Target: 6, LastReviewedNum: 5, LastReviewedAt: hoursAgo(1)},
			},
			newCards:      []Card{},
			wantFront:     "A",
			wantCardsLeft: 0,
			wantNewLeft:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDeck(tt.totalReviews, tt.cards, tt.newCards)
			got, err := d.GetNextCard()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got a card %q", got.FrontContent)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.FrontContent != tt.wantFront {
				t.Errorf("card = %q, want %q", got.FrontContent, tt.wantFront)
			}
			if len(d.Cards) != tt.wantCardsLeft {
				t.Errorf("cards left = %d, want %d", len(d.Cards), tt.wantCardsLeft)
			}
			if len(d.NewCards) != tt.wantNewLeft {
				t.Errorf("new cards left = %d, want %d", len(d.NewCards), tt.wantNewLeft)
			}
		})
	}
}

// newDeck builds a deck with a valid heap.
func newDeck(totalReviews int32, cards []Card, newCards []Card) *Deck {
	d := &Deck{TotalReviews: totalReviews, Cards: CardHeap(cards), NewCards: newCards}
	heap.Init(&d.Cards)
	return d
}
