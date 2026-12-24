package trip

import (
	"time"

	"github.com/google/uuid"
)

type coordinates struct {
	Latitude  *float64 `json:"latitude" validate:"required,gte=-90,lte=90"`
	Longitude *float64 `json:"longitude" validate:"required,gte=-180,lte=180"`
}

type createTripCommand struct {
	CommandID  uuid.UUID   `json:"command_id" validate:"required"`
	UserID     uuid.UUID   `json:"user_id" validate:"required"`
	DriverID   uuid.UUID   `json:"driver_id" validate:"required"`
	StartPoint coordinates `json:"start_point" validate:"required"`
	EndPoint   coordinates `json:"end_point" validate:"required"`
	Price      *int64      `json:"price" validate:"required,gte=0"`
	IssuedAt   time.Time   `json:"issued_at" validate:"required"`
}
