package core

import "math/rand/v2"

const DeckSize = 52

type Deck struct {
	Cards [DeckSize]Card
	i int
}

func NewDeck() Deck {
	deck := Deck{}
	for i := range 52 {
		deck.Cards[i] = Card(i+1)
	}
	return deck
}

func (d *Deck) Reset() {
	d.i = 0
}

func (d *Deck) Shuffle() {
	d.Reset()
	rand.Shuffle(DeckSize, func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})
}

// Draw returns a slice of Cards.
//
// The returned slice will contain up to n cards.
// The slice may be smaller, if there are fewer cards than n remaining in the deck.
func (d *Deck) Draw(n int) []Card {
	cards := make([]Card, 0, n)
	for n > 0 && d.i < DeckSize {
		cards = append(cards, d.Cards[d.i])
		d.i++
		n--
	}
	return cards
}
