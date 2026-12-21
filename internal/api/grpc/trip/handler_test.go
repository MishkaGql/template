package trip

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MishkaGql/template/gen/proto/trip/v1"
	tripapp "github.com/MishkaGql/template/internal/core/application/trip"
	"github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

func TestRPCMethods(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	id, userID, driverID := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	point := trip.Coordinates{Latitude: 55, Longitude: 83}
	coords := &tripv1.Coordinates{Latitude: proto.Float64(55), Longitude: proto.Float64(83)}
	input := tripapp.Input{
		UserID:     userID,
		DriverID:   driverID,
		Price:      500,
		StartPoint: tripapp.Coordinates(point),
		EndPoint:   tripapp.Coordinates(point),
	}
	active := &trip.Trip{
		ID:         id,
		UserID:     userID,
		DriverID:   driverID,
		Price:      500,
		StartPoint: point,
		EndPoint:   point,
		Status:     trip.StatusActive,
		StartedAt:  now,
	}
	completed := *active
	finishedAt := now.Add(time.Minute)
	completed.Status, completed.FinishedAt = trip.StatusCompleted, &finishedAt
	position := trip.Position{ID: 1, TripID: id, Coordinates: point, RecordedAt: now}

	activeResponse := &tripv1.Trip{
		Id:         id.String(),
		UserId:     userID.String(),
		DriverId:   driverID.String(),
		Price:      500,
		StartPoint: coords,
		EndPoint:   coords,
		Status:     tripv1.TripStatus_TRIP_STATUS_ACTIVE,
		StartedAt:  timestamppb.New(now),
	}
	completedResponse := proto.CloneOf(activeResponse)
	completedResponse.Status = tripv1.TripStatus_TRIP_STATUS_COMPLETED
	completedResponse.FinishedAt = timestamppb.New(finishedAt)

	positionResponse := &tripv1.Position{
		Id:          1,
		TripId:      id.String(),
		Coordinates: coords,
		RecordedAt:  timestamppb.New(now),
	}

	tests := []struct {
		name   string
		cancel bool
		call   func(context.Context, *Handler) (proto.Message, error)
		mock   func(*MockService, error)
		want   proto.Message
	}{
		{
			name: "CreateTrip",
			call: func(ctx context.Context, h *Handler) (proto.Message, error) {
				return h.CreateTrip(ctx, &tripv1.TripData{
					UserId:     userID.String(),
					DriverId:   driverID.String(),
					StartPoint: coords,
					EndPoint:   coords,
					Price:      proto.Int64(500),
				})
			},
			mock: func(s *MockService, err error) { s.EXPECT().CreateTrip(gomock.Any(), input).Return(active, err) },
			want: activeResponse,
		},
		{
			name: "GetTrip",
			call: func(ctx context.Context, h *Handler) (proto.Message, error) {
				return h.GetTrip(ctx, &tripv1.GetTripRequest{TripId: id.String()})
			},
			mock: func(s *MockService, err error) { s.EXPECT().GetTrip(gomock.Any(), id).Return(active, err) },
			want: activeResponse,
		},
		{
			name:   "FinishTrip",
			cancel: true,
			call: func(ctx context.Context, h *Handler) (proto.Message, error) {
				return h.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: id.String()})
			},
			mock: func(s *MockService, err error) { s.EXPECT().FinishTrip(gomock.Any(), id).Return(&completed, err) },
			want: completedResponse,
		},
		{
			name:   "AddPosition",
			cancel: true,
			call: func(ctx context.Context, h *Handler) (proto.Message, error) {
				return h.AddPosition(ctx, &tripv1.AddPositionRequest{
					TripId:      id.String(),
					Coordinates: coords,
					RecordedAt:  timestamppb.New(now),
				})
			},
			mock: func(s *MockService, err error) {
				s.EXPECT().
					CreatePosition(gomock.Any(), id, tripapp.PositionInput{
						Coords:     tripapp.Coordinates(point),
						RecordedAt: now,
					}).
					Return(&position, err)
			},
			want: positionResponse,
		},
		{
			name: "ListPositions",
			call: func(ctx context.Context, h *Handler) (proto.Message, error) {
				return h.ListPositions(ctx, &tripv1.ListPositionsRequest{
					TripId: id.String(),
					From:   timestamppb.New(now),
					Limit:  1,
				})
			},
			mock: func(s *MockService, err error) {
				before := position
				before.RecordedAt = now.Add(-time.Minute)
				s.EXPECT().ListPositions(gomock.Any(), id).Return([]trip.Position{before, position, position}, err)
			},
			want: &tripv1.ListPositionsResponse{Positions: []*tripv1.Position{positionResponse}},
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
				service := NewMockService(gomock.NewController(t))
				method.mock(service, failure.err)

				var cancelled []uuid.UUID
				h := NewHandler(service, func(id uuid.UUID) { cancelled = append(cancelled, id) }, logger)

				response, err := method.call(t.Context(), h)
				if got := status.Code(err); got != failure.code {
					t.Fatalf("status = %v, want %v (err = %v)", got, failure.code, err)
				}
				if failure.err == nil {
					if !proto.Equal(method.want, response) {
						t.Errorf("response = %v, want %v", response, method.want)
					}
				} else if strings.Contains(err.Error(), "private details") {
					t.Errorf("response exposes internal error: %v", err)
				}
				if method.cancel && failure.err == nil {
					if len(cancelled) != 1 || cancelled[0] != id {
						t.Errorf("cancelled trips = %v, want [%v]", cancelled, id)
					}
				} else if len(cancelled) != 0 {
					t.Errorf("unexpected cancelled trips: %v", cancelled)
				}
			})
		}
	}
}

func TestAddPositionRejectsInvalidTimestamp(t *testing.T) {
	h := NewHandler(NewMockService(gomock.NewController(t)), nil, slog.New(slog.DiscardHandler))

	_, err := h.AddPosition(t.Context(), &tripv1.AddPositionRequest{
		TripId: uuid.NewString(),
		Coordinates: &tripv1.Coordinates{
			Latitude:  proto.Float64(55),
			Longitude: proto.Float64(83),
		},
		RecordedAt: &timestamppb.Timestamp{Nanos: -1},
	})
	if got := status.Code(err); got != codes.InvalidArgument {
		t.Fatalf("status = %v, want %v (err = %v)", got, codes.InvalidArgument, err)
	}
}
