package core

import (
	"slices"
	"testing"
)

func TestDeckShuffle(t *testing.T) {
	deck1 := NewDeck()
	deck2 := NewDeck()
	if deck1.Cards != deck2.Cards {
		t.Errorf("initial decks are not equal")	
	}
	deck2.Shuffle()
	if deck1.Cards == deck2.Cards {
		t.Errorf("decks are equal after shuffle")
	}
}

func TestDeckDraw(t *testing.T) {
	deck := NewDeck()
	cards := []Card{ Card(1), Card(2)}
	drawn := deck.Draw(2)
	if !slices.Equal(cards, drawn) {
		t.Errorf("got unexpected cards on draw: %v", drawn)
	}
}
