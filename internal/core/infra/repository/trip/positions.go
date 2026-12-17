package trip

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func (r *Repository) CreatePosition(ctx context.Context, position *trip.Position) (*trip.Position, error) {
	sql := `
		INSERT INTO trip_positions (trip_id, latitude, longitude, recorded_at)
		VALUES (@trip_id, @latitude, @longitude, @recorded_at)
		RETURNING *
	`
	args := pgx.StructArgs(toPositionEntity(position))

	entity, err := r.dao.QueryOne[PositionEntity](ctx, sql, args)
	if err != nil {
		return nil, errs.NewInternal(fmt.Errorf("create trip position: %w", err))
	}

	saved := toPositionDomain(entity)
	return &saved, nil
}

func (r *Repository) UpdateLastPositionAt(ctx context.Context, position *trip.Position) error {
	sql := `
        UPDATE trips
        SET last_position_at = @recorded_at, updated_at = now()
        WHERE id = @trip_id
          AND (last_position_at IS NULL OR last_position_at < @recorded_at)`
	args := pgx.StrictNamedArgs{"trip_id": position.TripID, "recorded_at": position.RecordedAt}

	if _, err := r.dao.Exec(ctx, sql, args); err != nil {
		return errs.NewInternal(fmt.Errorf("update trip last position at: %w", err))
	}

	return nil
}

func (r *Repository) ListTripPositions(ctx context.Context, id uuid.UUID) ([]trip.Position, error) {
	sql := `
		SELECT * FROM trip_positions
		WHERE trip_id = @trip_id
		ORDER BY recorded_at ASC, id ASC
	`
	args := pgx.StrictNamedArgs{"trip_id": id}

	entities, err := r.dao.QueryMany[PositionEntity](ctx, sql, args)
	if err != nil {
		return nil, errs.NewInternal(fmt.Errorf("list trip positions: %w", err))
	}

	return toPositionDomains(entities), nil
}
