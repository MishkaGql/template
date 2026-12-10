package trip

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	tripv1 "github.com/MishkaGql/template/gen/trip/v1"
	application "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func TestRPCMethods(t *testing.T) {
	id, userID, driverID := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	point := trip.Coordinates{Latitude: 55, Longitude: 83}
	coords := &tripv1.Coordinates{Latitude: 55, Longitude: 83}
	input := application.Input{UserID: userID, DriverID: driverID, Price: 500, StartPoint: application.Coordinates(point), EndPoint: application.Coordinates(point)}
	active := &trip.Trip{
		ID: id, UserID: userID, DriverID: driverID, Price: 500, StartPoint: point, EndPoint: point,
		Status: trip.StatusActive, StartedAt: now,
	}
	completed := *active
	completed.Status, completed.FinishedAt = trip.StatusCompleted, &now
	position := trip.Position{ID: 1, TripID: id, Coordinates: point, RecordedAt: now}

	tests := []struct {
		name   string
		cancel bool
		call   func(context.Context, *Handler) (any, error)
		mock   func(*MockUseCases, error)
		want   any
	}{
		{
			name: "CreateTrip",
			call: func(ctx context.Context, h *Handler) (any, error) {
				return h.CreateTrip(ctx, &tripv1.CreateTripRequest{
					UserId: userID.String(), DriverId: driverID.String(),
					StartPoint: coords, EndPoint: coords, Price: 500,
				})
			},
			mock: func(s *MockUseCases, err error) { s.EXPECT().Create(gomock.Any(), input).Return(active, err) },
			want: toTrip(active),
		},
		{
			name: "GetTrip",
			call: func(ctx context.Context, h *Handler) (any, error) {
				return h.GetTrip(ctx, &tripv1.GetTripRequest{TripId: id.String()})
			},
			mock: func(s *MockUseCases, err error) { s.EXPECT().Get(gomock.Any(), id).Return(active, err) },
			want: toTrip(active),
		},
		{
			name: "FinishTrip", cancel: true,
			call: func(ctx context.Context, h *Handler) (any, error) {
				return h.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: id.String()})
			},
			mock: func(s *MockUseCases, err error) { s.EXPECT().Finish(gomock.Any(), id).Return(&completed, err) },
			want: toTrip(&completed),
		},
		{
			name: "AddPosition", cancel: true,
			call: func(ctx context.Context, h *Handler) (any, error) {
				return h.AddPosition(ctx, &tripv1.AddPositionRequest{TripId: id.String(), Coordinates: coords, RecordedAt: timestamppb.New(now)})
			},
			mock: func(s *MockUseCases, err error) {
				s.EXPECT().CreateTripPosition(gomock.Any(), id, application.PositionInput{Coords: application.Coordinates(point), RecordedAt: now}).Return(&position, err)
			},
			want: toPosition(&position),
		},
		{
			name: "ListPositions",
			call: func(ctx context.Context, h *Handler) (any, error) {
				return h.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: id.String(), From: timestamppb.New(now), Limit: 1})
			},
			mock: func(s *MockUseCases, err error) {
				before := position
				before.RecordedAt = now.Add(-time.Minute)
				s.EXPECT().ListTripPositions(gomock.Any(), id).Return([]trip.Position{before, position, position}, err)
			},
			want: &tripv1.ListPositionsResponse{Positions: []*tripv1.Position{toPosition(&position)}},
		},
	}

	statuses := []struct {
		code codes.Code
		err  error
	}{
		{codes.OK, nil},
		{codes.InvalidArgument, errs.NewValidation()},
		{codes.NotFound, errs.New(trip.CodeTripNotFound, "not found", nil)},
		{codes.FailedPrecondition, errs.New(trip.CodeTripAlreadyCompleted, "completed", nil)},
		{codes.AlreadyExists, errs.New(trip.CodeDriverBusy, "driver busy", nil)},
		{codes.Internal, errors.New("private details")},
	}

	for _, method := range tests {
		for _, failure := range statuses {
			t.Run(method.name+"/"+failure.code.String(), func(t *testing.T) {
				service := NewMockUseCases(gomock.NewController(t))
				method.mock(service, failure.err)
				var cancelled []uuid.UUID
				h := NewHandler(service, func(id uuid.UUID) { cancelled = append(cancelled, id) }, testLogger())
				response, err := method.call(t.Context(), h)
				require.Equal(t, failure.code, status.Code(err))
				if failure.err == nil {
					require.Equal(t, method.want, response)
				} else {
					require.NotContains(t, err.Error(), "private details")
				}
				if method.cancel && failure.err == nil {
					require.Equal(t, []uuid.UUID{id}, cancelled)
				} else {
					require.Empty(t, cancelled)
				}
			})
		}
	}
}

func TestRPCInvalidRequests(t *testing.T) {
	h := NewHandler(NewMockUseCases(gomock.NewController(t)), nil, testLogger())
	ctx, id := t.Context(), uuid.NewString()
	_, err := h.CreateTrip(ctx, nil)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.CreateTrip(ctx, &tripv1.CreateTripRequest{UserId: id, DriverId: id})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.GetTrip(ctx, nil)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: "bad-uuid"})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.AddPosition(ctx, &tripv1.AddPositionRequest{TripId: id, Coordinates: &tripv1.Coordinates{}})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.AddPosition(ctx, &tripv1.AddPositionRequest{TripId: id, Coordinates: &tripv1.Coordinates{}, RecordedAt: &timestamppb.Timestamp{Nanos: -1}})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	_, err = h.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: id, Limit: -1})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
