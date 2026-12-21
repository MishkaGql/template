package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/MishkaGql/template/internal/core/errs"
)

const tripIDArg = "trip_id"

func (r *Repository) InsertProcessedCommand(ctx context.Context, commandID, tripID uuid.UUID) (bool, error) {
	sql := `
		INSERT INTO processed_commands (command_id, trip_id)
		VALUES (@command_id, @trip_id) ON CONFLICT (command_id) DO NOTHING
	`
	args := pgx.StrictNamedArgs{"command_id": commandID, tripIDArg: tripID}

	tag, err := r.dao.Exec(ctx, sql, args)
	if err != nil {
		return false, errs.NewInternal(err)
	}

	return tag.RowsAffected() == 1, nil
}
