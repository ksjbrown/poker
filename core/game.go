package core

import "github.com/google/uuid"

type Game struct {
	ID GameID
}

type GameID uuid.UUID
