package core

import (
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// Action represents a player action
type Action struct {
	ID ActionID
	RoundID RoundID
	Index int
	PlayerID PlayerID
	Type  ActionType
	Value int
}

type ActionID uuid.UUID

type ActionType int

const (
	SmallBlind ActionType = 1
	BigBlind   ActionType = 2
	Fold       ActionType = 3
	Check      ActionType = 4
	See        ActionType = 5
	Raise      ActionType = 6
	AllIn      ActionType = 7
)

type Actions []Action

// NextPlayer returns the player that should play next, given the sequence of playing players
//
// It does not verify the validity of actions
func (a Actions) NextPlayer(players []*Player) (*Player, error) {
	// if no argument players, return nil
	if len(players) == 0 {
		return nil, errors.New("no argument players")
	}
	// if no actions, first player should play
	if len(a) == 0 {
		return players[0], nil
	}
	// otherwise, the player next to the last player should play
	lastPlayerId := a[len(a)-1].PlayerID
	lastPlayerIdIndex := slices.IndexFunc(players, func(p *Player) bool {
		return p.ID == lastPlayerId
	})
	if lastPlayerIdIndex == -1 {
		return nil, fmt.Errorf("last player id '%s' not present in argument players: %v",lastPlayerId, players)
	}
	nextPlayerIdIndex := (lastPlayerIdIndex+1) % len(players)
	return players[nextPlayerIdIndex], nil
}
