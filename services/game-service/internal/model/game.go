package model

import (
	"time"

	"github.com/google/uuid"
)

type GameStatus string

const (
	GameStatusWaiting    GameStatus = "waiting"
	GameStatusInProgress GameStatus = "in_progress"
	GameStatusFinished   GameStatus = "finished"
	GameStatusAborted    GameStatus = "aborted"
)

type TileType string

const (
	TileTypeNumber   TileType = "number"
	TileTypeOperator TileType = "operator"
	TileTypeEquals   TileType = "equals"
)

type Tile struct {
	ID     string   `json:"id"`
	Type   TileType `json:"type"`
	Value  string   `json:"value"`
	Points int      `json:"points"`
}

type BoardPosition struct {
	Row  int  `json:"row"`
	Col  int  `json:"col"`
	Tile Tile `json:"tile,omitempty"`
}

type Move struct {
	ID            uuid.UUID       `json:"id"`
	PlayerID      uuid.UUID       `json:"player_id"`
	Positions     []BoardPosition `json:"positions"`
	Equation      string          `json:"equation"`
	PointsScored  int             `json:"points_scored"`
	Timestamp     time.Time       `json:"timestamp"`
}

type Player struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Score    int       `json:"score"`
	Hand     []Tile    `json:"hand"`
	IsTurn   bool      `json:"is_turn"`
}

type Game struct {
	ID                uuid.UUID       `json:"id"`
	Players           []Player        `json:"players"`
	Board             []BoardPosition `json:"board"`
	Status            GameStatus      `json:"status"`
	CurrentPlayerID   uuid.UUID       `json:"current_player_id"`
	Moves             []Move          `json:"moves"`
	TileBag           []Tile          `json:"tile_bag"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}