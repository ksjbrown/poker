package core

import "testing"

func TestCardSuit(t *testing.T) {
	tcs := []struct{
		card Card
		suit Suit
	} {
		{ Card(1), Clubs, },
		{ Card(13), Clubs, },
		{ Card(14), Diamonds, },
		{ Card(26), Diamonds, },
		{ Card(27), Hearts, },
	}
	for _, tc := range tcs {
		if tc.card.Suit() != tc.suit {
			t.Errorf("Card %d should have suit %d, got suit %d", tc.card, tc.suit, tc.card.Suit())
		}
	}
}
