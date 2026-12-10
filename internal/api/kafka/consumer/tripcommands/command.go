package tripcommands

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	application "github.com/MishkaGql/template/internal/core/application/trip"
)

type coordinates struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type createTripCommand struct {
	ID       uuid.UUID   `json:"command_id"`
	UserID   uuid.UUID   `json:"user_id"`
	DriverID uuid.UUID   `json:"driver_id"`
	Start    coordinates `json:"start_point"`
	End      coordinates `json:"end_point"`
	Price    *int64      `json:"price"`
	IssuedAt time.Time   `json:"issued_at"`
}

func decodeCommand(value []byte) (createTripCommand, error) {
	var cmd createTripCommand
	if err := json.Unmarshal(value, &cmd); err != nil {
		return cmd, fmt.Errorf("decode CreateTripCommand: %w", err)
	}
	if cmd.ID == uuid.Nil || cmd.UserID == uuid.Nil || cmd.DriverID == uuid.Nil || cmd.IssuedAt.IsZero() || cmd.Price == nil ||
		cmd.Start.Latitude == nil || cmd.Start.Longitude == nil || cmd.End.Latitude == nil || cmd.End.Longitude == nil {
		return cmd, errors.New("CreateTripCommand has missing or empty required fields")
	}
	return cmd, nil
}

func (cmd createTripCommand) input() application.Input {
	return application.Input{
		UserID: cmd.UserID, DriverID: cmd.DriverID, Price: *cmd.Price,
		StartPoint: application.Coordinates{Latitude: *cmd.Start.Latitude, Longitude: *cmd.Start.Longitude},
		EndPoint:   application.Coordinates{Latitude: *cmd.End.Latitude, Longitude: *cmd.End.Longitude},
	}
}
