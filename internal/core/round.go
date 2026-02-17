package core

import "github.com/google/uuid"

// Round represents a round of play in the game.
//
// 
type Round struct {
	ID RoundID
	GameID GameID
	Index int
	Players []*Player
	Actions []*Action
}

// NextAction returns a template for the next required action.
// 
// This action does not have a valid ActionID.
// The action may be nil, if no more actions are required for this round
func (r *Round) NextAction() (*Action, error) {
	panic("unimplemented")	
}

// ProcessAction 
func (r *Round) ProcessAction(a *Action) error {
	// Action should match this RoundID, and also the expected Index and PlayerID
	// Depending on the action, the actiontype and value must match
	panic("unimplemented")	
}

type RoundID uuid.UUID
