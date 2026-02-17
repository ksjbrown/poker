package core

import "github.com/google/uuid"

type Player struct{
	ID PlayerID
	Cards [2]Card
	Credits Credits
}

type PlayerID uuid.UUID

