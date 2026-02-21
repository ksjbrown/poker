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

// Suit is the numeric value of the card.
type Suit int

const (
	Clubs    Suit = 1
	Diamonds Suit = 2
	Hearts   Suit = 3
	Spades   Suit = 4
)

type Rank int

const (
	Ace   Rank = 0x1
	Two   Rank = 0x2
	Three Rank = 0x3
	Four  Rank = 0x4
	Five  Rank = 0x5
	Six   Rank = 0x6
	Seven Rank = 0x7
	Eight Rank = 0x8
	Nine  Rank = 0x9
	Ten   Rank = 0xA
	Jack  Rank = 0xB
	Queen Rank = 0xC
	King  Rank = 0xD
)

