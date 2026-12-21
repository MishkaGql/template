package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	tripdomain "github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
	"github.com/MishkaGql/template/internal/core/infra/repository/db"
	"github.com/MishkaGql/template/internal/core/worker/positions"
)

type Repository struct {
	dao *db.DAO
}

func NewRepository(pool *pgxpool.Pool, queryTimeout time.Duration) *Repository {
	return &Repository{
		dao: db.NewDAO(pool, queryTimeout),
	}
}

func (r *Repository) Create(ctx context.Context, t *tripdomain.Trip) (*tripdomain.Trip, error) {
	sql := `
		INSERT INTO trips (
			id, user_id, driver_id,
			start_latitude, start_longitude, end_latitude, end_longitude,
			price, status, started_at, finished_at
		) VALUES (
			@id, @user_id, @driver_id,
			@start_latitude, @start_longitude, @end_latitude, @end_longitude,
			@price, @status, @started_at, @finished_at
		)
		RETURNING *`
	args := pgx.StructArgs(toTripEntity(t))

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		const uniqueViolation = "23505"
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
			switch pgErr.ConstraintName {
			case "trips_user_id_one_active_trip_key":
				return nil, errs.New(tripdomain.CodeUserBusy, "User already has an active trip", err)

			case "trips_driver_id_status_idx":
				return nil, errs.New(tripdomain.CodeDriverBusy, "Driver already has an active trip", err)
			}
		}
		return nil, errs.NewInternal(fmt.Errorf("create trip: %w", err))
	}

	return toTripDomain(entity), nil
}

func (r *Repository) Finish(ctx context.Context, t *tripdomain.Trip) (*tripdomain.Trip, error) {
	sql := `
		UPDATE trips SET
			status          = @status,
			finished_at     = @finished_at,
			updated_at      = now()
		WHERE id = @id
		RETURNING *`
	args := pgx.StrictNamedArgs{
		"id":          t.ID,
		"status":      t.Status,
		"finished_at": t.FinishedAt,
	}

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(tripdomain.CodeTripNotFound, "Trip was not found", err)
		}
		return nil, errs.NewInternal(fmt.Errorf("finish trip: %w", err))
	}

	return toTripDomain(entity), nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*tripdomain.Trip, error) {
	sql := `SELECT * FROM trips WHERE id = @id`
	args := pgx.StrictNamedArgs{"id": id}

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(tripdomain.CodeTripNotFound, "Trip was not found", err)
		}
		return nil, errs.NewInternal(fmt.Errorf("get trip: %w", err))
	}

	return toTripDomain(entity), nil
}

func (r *Repository) GetForUpdate(ctx context.Context, id uuid.UUID) (*tripdomain.Trip, error) {
	if _, ok := db.GetTx(ctx); !ok {
		return nil, errs.NewInternal(errors.New("get trip for update requires a transaction"))
	}

	sql := `SELECT * FROM trips WHERE id = @id FOR UPDATE`
	args := pgx.StrictNamedArgs{"id": id}

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(tripdomain.CodeTripNotFound, "Trip was not found", err)
		}
		return nil, errs.NewInternal(fmt.Errorf("get trip for update: %w", err))
	}

	return toTripDomain(entity), nil
}

func (r *Repository) SaveStatusHistory(ctx context.Context, h *tripdomain.StatusHistory) error {
	sql := `
		INSERT INTO trip_status_history (trip_id, from_status, to_status)
		VALUES (@trip_id, @from_status, @to_status);
	`
	args := pgx.StructArgs(toStatusHistoryEntity(h))

	_, err := r.dao.Exec(ctx, sql, args)
	if err != nil {
		return errs.NewInternal(fmt.Errorf("save status history: %w", err))
	}

	return nil
}

func (r *Repository) FindStale(ctx context.Context, age time.Duration) ([]positions.Trip, error) {
	sql := `
		SELECT id, driver_id FROM trips
        WHERE
			status = 'active' AND
			COALESCE(last_position_at, started_at) < now() - @age::interval
        ORDER BY COALESCE(last_position_at, started_at), id`
	args := pgx.StrictNamedArgs{"age": age}

	return r.dao.QueryMany[positions.Trip](ctx, sql, args)
}
