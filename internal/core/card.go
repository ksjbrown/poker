package core

// Card represents a single playing card.
//
// Valid values are 1-52, where 1=Ace of Clubs, 52=King of Spades
type Card int

func (c Card) Suit() Suit {
	return Suit(((c - 1) / 13) + 1)
}

func (c Card) Rank() Rank {
	return Rank(((c - 1) % 13) + 1)
}
