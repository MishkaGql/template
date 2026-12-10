package trip

import (
	"context"

	"github.com/google/uuid"

	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
)

func (r *Repository) Claim(ctx context.Context, commandID, tripID uuid.UUID) (bool, error) {
	if _, ok := db.ExtractTx(ctx); !ok {
		return false, errs.NewInternal(nil)
	}

	tag, err := r.dao.Exec(ctx, `INSERT INTO processed_commands (command_id, trip_id)
		VALUES ($1, $2) ON CONFLICT (command_id) DO NOTHING`, commandID, tripID)
	if err != nil {
		return false, errs.NewInternal(err)
	}
	return tag.RowsAffected() == 1, nil
}
