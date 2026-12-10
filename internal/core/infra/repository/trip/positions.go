package trip

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func (r *Repository) CreateTripPosition(ctx context.Context, position *trip.Position) (*trip.Position, error) {
	sql := `
	WITH updated AS (
        UPDATE trips
        SET last_position_at = GREATEST(last_position_at, @recorded_at), updated_at = now()
        WHERE id = @trip_id
        RETURNING id
    )
    INSERT INTO trip_positions (trip_id, latitude, longitude, recorded_at)
    SELECT id, @latitude, @longitude, @recorded_at FROM updated
	RETURNING *`
	args := pgx.StructArgs(toPositionEntity(position))

	entity, err := r.dao.QueryOne[PositionEntity](ctx, sql, args)
	if err != nil {
		return nil, errs.NewInternal(err)
	}

	saved := toPositionDomain(entity)
	return &saved, nil
}

func (r *Repository) ListTripPositions(ctx context.Context, id uuid.UUID) ([]trip.Position, error) {
	sql := `
		SELECT * FROM trip_positions
		WHERE trip_id = @trip_id
		ORDER BY recorded_at ASC, id ASC
	`
	args := pgx.NamedArgs{"trip_id": id}

	entities, err := r.dao.QueryMany[PositionEntity](ctx, sql, args)
	if err != nil {
		return nil, errs.NewInternal(err)
	}

	return toPositionDomains(entities), nil
}
