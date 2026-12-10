package trip

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MishkaGql/template/internal/core/domain/trip"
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

func (r *Repository) Create(ctx context.Context, t *trip.Trip) (*trip.Trip, error) {
	sql := `
	INSERT INTO trips (
	    id, user_id, driver_id,
	    start_latitude, start_longitude,
	    end_latitude, end_longitude,
	    price, status, started_at, finished_at
	) VALUES (
	    @id, @user_id, @driver_id,
	    @start_latitude, @start_longitude,
	    @end_latitude, @end_longitude,
	    @price, @status, @started_at, @finished_at
	)
	RETURNING *`
	args := pgx.StructArgs(toTripEntity(t))

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		const uniqueViolation = "23505"
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
			switch pgErr.ConstraintName {
			case "trips_driver_id_status_idx", "trips_driver_id_one_active_trip_key":
				return nil, errs.New(trip.CodeDriverBusy, "Driver already has an active trip", err)
			case "trips_user_id_one_active_trip_key":
				return nil, errs.New(trip.CodeUserBusy, "User already has an active trip", err)
			}
		}
		return nil, errs.NewInternal(err)
	}

	return toTripDomain(entity), nil
}

func (r *Repository) Update(ctx context.Context, t *trip.Trip) (*trip.Trip, error) {
	sql := `
	UPDATE trips SET
	    user_id         = @user_id,
	    driver_id       = @driver_id,
	    start_latitude  = @start_latitude,
	    start_longitude = @start_longitude,
	    end_latitude    = @end_latitude,
	    end_longitude   = @end_longitude,
	    price           = @price,
	    status          = @status,
	    started_at      = @started_at,
	    finished_at     = @finished_at,
	    updated_at      = now()
	WHERE id = @id
	RETURNING *`
	args := pgx.StructArgs(toTripEntity(t))

	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(trip.CodeTripNotFound, "Trip was not found", err)
		}
		return nil, errs.NewInternal(err)
	}

	return toTripDomain(entity), nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	const sql = `SELECT * FROM trips WHERE id = @id`
	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, pgx.NamedArgs{"id": id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.New(trip.CodeTripNotFound, "Trip was not found", err)
	}
	if err != nil {
		return nil, errs.NewInternal(err)
	}
	return toTripDomain(entity), nil
}

func (r *Repository) GetForUpdate(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	if _, ok := db.ExtractTx(ctx); !ok {
		return nil, errs.NewInternal(nil)
	}

	const sql = `SELECT * FROM trips WHERE id = @id FOR UPDATE`
	entity, err := r.dao.QueryOne[TripEntity](ctx, sql, pgx.NamedArgs{"id": id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.New(trip.CodeTripNotFound, "Trip was not found", err)
	}
	if err != nil {
		return nil, errs.NewInternal(err)
	}
	return toTripDomain(entity), nil
}

func (r *Repository) SaveStatusHistory(ctx context.Context, h *trip.StatusHistory) error {
	sql := `
	INSERT INTO trip_status_history (trip_id, from_status, to_status)
	VALUES (@trip_id, @from_status, @to_status);
	`
	args := pgx.StructArgs(toStatusHistoryEntity(h))

	_, err := r.dao.Exec(ctx, sql, args)
	if err != nil {
		return errs.NewInternal(err)
	}

	return nil
}

func (r *Repository) FindStale(ctx context.Context, age time.Duration) ([]positions.Trip, error) {
	sql := `SELECT id, driver_id FROM trips
        WHERE status = 'active'
          AND COALESCE(last_position_at, started_at) < now() - @age::interval
        ORDER BY COALESCE(last_position_at, started_at), id`
	args := pgx.NamedArgs{"age": age}

	return r.dao.QueryMany[positions.Trip](ctx, sql, args)
}
