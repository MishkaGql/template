package contract_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"buf.build/go/protovalidate"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	tripv1 "github.com/MishkaGql/template/gen/proto/trip/v1"
	"github.com/MishkaGql/template/internal/container"
	grpcinterceptors "github.com/MishkaGql/template/internal/core/api/grpc/interceptors"
	grpctrip "github.com/MishkaGql/template/internal/core/api/grpc/trip"
	healthhttp "github.com/MishkaGql/template/internal/core/api/http/health"
	httptrip "github.com/MishkaGql/template/internal/core/api/http/trip"
	"github.com/MishkaGql/template/internal/core/application/trip"
	domain "github.com/MishkaGql/template/internal/core/domain/trip"
	"github.com/MishkaGql/template/internal/core/errs"
)

type store struct {
	trip      *domain.Trip
	positions []*domain.Position
	fail      map[string]error
}

func (s *store) CreateTrip(_ context.Context, input trip.Input) (*domain.Trip, error) {
	if err := s.fail["CreateTrip"]; err != nil {
		return nil, err
	}
	if s.trip != nil && s.trip.DriverID == input.DriverID && s.trip.Status == domain.StatusActive {
		return nil, errs.New(domain.CodeDriverBusy, "Driver already has an active trip", nil)
	}
	t, err := domain.New(input.UserID, input.DriverID, input.Price,
		domain.Coordinates(input.StartPoint), domain.Coordinates(input.EndPoint))
	if err != nil {
		return nil, err
	}
	s.trip = t
	return t, nil
}

func (s *store) GetTrip(_ context.Context, id uuid.UUID) (*domain.Trip, error) {
	if err := s.fail["GetTrip"]; err != nil {
		return nil, err
	}
	if s.trip == nil || s.trip.ID != id {
		return nil, errs.New(domain.CodeTripNotFound, "Trip was not found", nil)
	}
	return s.trip, nil
}

func (s *store) FinishTrip(ctx context.Context, id uuid.UUID) (*domain.Trip, error) {
	if err := s.fail["FinishTrip"]; err != nil {
		return nil, err
	}
	t, err := s.GetTrip(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := t.Complete(time.Now()); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *store) CreatePosition(ctx context.Context, id uuid.UUID, input trip.PositionInput) (*domain.Position, error) {
	if err := s.fail["AddPosition"]; err != nil {
		return nil, err
	}
	t, err := s.GetTrip(ctx, id)
	if err != nil {
		return nil, err
	}
	p, err := t.AddPosition(domain.Coordinates(input.Coords), input.RecordedAt)
	if err != nil {
		return nil, err
	}
	p.ID = int64(len(s.positions) + 1)
	s.positions = append(s.positions, p)
	return p, nil
}

func (s *store) ListPositions(ctx context.Context, id uuid.UUID) ([]*domain.Position, error) {
	if err := s.fail["ListPositions"]; err != nil {
		return nil, err
	}
	if _, err := s.GetTrip(ctx, id); err != nil {
		return nil, err
	}
	return s.positions, nil
}

func TestHTTPContract(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	data := &store{}
	router, err := container.NewRouter(
		httptrip.NewHandler(data, logger, func(uuid.UUID) {}),
		healthhttp.NewHandler(nil, health.NewServer()),
		logger,
	)
	if err != nil {
		t.Fatal(err)
	}

	request := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s returned %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
		}
		mime := "application/json"
		if want >= 400 {
			mime = "application/problem+json"
		}
		if got := rec.Header().Get("Content-Type"); got != mime {
			t.Fatalf("%s %s content type = %q, want %q", method, path, got, mime)
		}
		return rec
	}

	body := `{"user_id":"5cb72c04-7650-45c9-a79b-bcdba0631e0c","driver_id":"8860b315-ec86-42eb-a17c-7c163d721ff5","start_point":{"latitude":55,"longitude":83},"end_point":{"latitude":56,"longitude":84},"price":1450}`
	created := request(http.MethodPost, "/api/v1/trips", body, http.StatusCreated)
	id := data.trip.ID.String()
	if got := created.Header().Get("Location"); got != "/api/v1/trips/"+id {
		t.Fatalf("Location = %q", got)
	}
	path := "/api/v1/trips/" + id
	request(http.MethodGet, path, "", http.StatusOK)
	busy := request(http.MethodPost, "/api/v1/trips", body, http.StatusConflict)
	var busyProblem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(busy.Body.Bytes(), &busyProblem); err != nil || busyProblem.Code != "driver_busy" {
		t.Fatalf("busy response = %s: %v", busy.Body.String(), err)
	}
	position := `{"coordinates":{"latitude":55,"longitude":83},"recorded_at":"2026-01-02T03:04:05Z"}`
	request(http.MethodPost, path+"/positions", position, http.StatusCreated)
	list := request(http.MethodGet, path+"/positions", "", http.StatusOK)
	var route struct {
		Positions []json.RawMessage `json:"positions"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &route); err != nil || len(route.Positions) != 1 {
		t.Fatalf("route response = %s: %v", list.Body.String(), err)
	}
	request(http.MethodPost, path+"/finish", "", http.StatusOK)
	conflict := request(http.MethodPost, path+"/finish", "", http.StatusConflict)
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(conflict.Body.Bytes(), &problem); err != nil || problem.Code != "trip_completed" {
		t.Fatalf("problem response = %s: %v", conflict.Body.String(), err)
	}
	request(http.MethodGet, "/api/v1/trips/"+uuid.NewString(), "", http.StatusNotFound)
	request(http.MethodPost, "/api/v1/trips", `{"price":-1}`, http.StatusBadRequest)
	request(http.MethodGet, "/health", "", http.StatusOK)
	request(http.MethodGet, "/ready", "", http.StatusOK)
}

func TestGRPCContract(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	data := &store{}
	validator, err := protovalidate.New()
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(
		grpcinterceptors.Recover(logger),
		grpcinterceptors.Validator(validator, logger),
	))
	tripv1.RegisterTripServiceServer(server, grpctrip.NewHandler(data, func(uuid.UUID) {}, logger))
	listener := bufconn.Listen(1024 * 1024)
	serveErrors := make(chan error, 1)
	go func() { serveErrors <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		if err := <-serveErrors; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("serve gRPC: %v", err)
		}
	})

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close gRPC connection: %v", err)
		}
	})
	client := tripv1.NewTripServiceClient(conn)
	ctx := t.Context()
	lat, lon, price := 55.0, 83.0, int64(1450)
	createReq := &tripv1.CreateTripRequest{
		UserId:     "5cb72c04-7650-45c9-a79b-bcdba0631e0c",
		DriverId:   "8860b315-ec86-42eb-a17c-7c163d721ff5",
		StartPoint: &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		EndPoint:   &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		Price:      &price,
	}
	created, err := client.CreateTrip(ctx, createReq)
	if err != nil || created.GetId() == "" || created.GetStatus() != tripv1.TripStatus_TRIP_STATUS_ACTIVE {
		t.Fatalf("CreateTrip = %v, %v", created, err)
	}
	id := created.GetId()
	_, err = client.CreateTrip(ctx, createReq)
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("duplicate CreateTrip code = %v", status.Code(err))
	}
	if _, err := client.GetTrip(ctx, &tripv1.GetTripRequest{TripId: id}); err != nil {
		t.Fatal(err)
	}
	_, err = client.AddPosition(ctx, &tripv1.AddPositionRequest{
		TripId:      id,
		Coordinates: &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		RecordedAt:  timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
	})
	if err != nil {
		t.Fatal(err)
	}
	list, err := client.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: id})
	if err != nil || len(list.GetPositions()) != 1 {
		t.Fatalf("ListPositions = %v, %v", list, err)
	}
	finished, err := client.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: id})
	if err != nil || finished.GetStatus() != tripv1.TripStatus_TRIP_STATUS_COMPLETED {
		t.Fatalf("FinishTrip = %v, %v", finished, err)
	}
	_, err = client.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: id})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("repeated FinishTrip code = %v", status.Code(err))
	}
	_, err = client.GetTrip(ctx, &tripv1.GetTripRequest{TripId: uuid.NewString()})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("missing GetTrip code = %v", status.Code(err))
	}
	_, err = client.GetTrip(ctx, &tripv1.GetTripRequest{TripId: "bad"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid GetTrip code = %v", status.Code(err))
	}

	checkCode := func(method string, err error, want codes.Code) {
		t.Helper()
		if got := status.Code(err); got != want {
			t.Errorf("%s code = %v, want %v", method, got, want)
		}
	}

	_, err = client.CreateTrip(ctx, &tripv1.CreateTripRequest{})
	checkCode("CreateTrip invalid", err, codes.InvalidArgument)
	_, err = client.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: "bad"})
	checkCode("FinishTrip invalid", err, codes.InvalidArgument)
	_, err = client.AddPosition(ctx, &tripv1.AddPositionRequest{TripId: "bad"})
	checkCode("AddPosition invalid", err, codes.InvalidArgument)
	_, err = client.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: "bad"})
	checkCode("ListPositions invalid", err, codes.InvalidArgument)

	missingID := uuid.NewString()
	_, err = client.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: missingID})
	checkCode("FinishTrip missing", err, codes.NotFound)
	positionReq := &tripv1.AddPositionRequest{
		TripId:      missingID,
		Coordinates: &tripv1.Coordinates{Latitude: &lat, Longitude: &lon},
		RecordedAt:  timestamppb.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
	}
	_, err = client.AddPosition(ctx, positionReq)
	checkCode("AddPosition missing", err, codes.NotFound)
	_, err = client.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: missingID})
	checkCode("ListPositions missing", err, codes.NotFound)

	positionReq.TripId = id
	_, err = client.AddPosition(ctx, positionReq)
	checkCode("AddPosition completed", err, codes.FailedPrecondition)

	internalCases := []struct {
		method string
		call   func() error
	}{
		{"CreateTrip", func() error { _, err := client.CreateTrip(ctx, createReq); return err }},
		{"GetTrip", func() error { _, err := client.GetTrip(ctx, &tripv1.GetTripRequest{TripId: id}); return err }},
		{"FinishTrip", func() error { _, err := client.FinishTrip(ctx, &tripv1.FinishTripRequest{TripId: id}); return err }},
		{"AddPosition", func() error { _, err := client.AddPosition(ctx, positionReq); return err }},
		{"ListPositions", func() error {
			_, err := client.ListPositions(ctx, &tripv1.ListPositionsRequest{TripId: id})
			return err
		}},
	}
	for _, tc := range internalCases {
		data.fail = map[string]error{tc.method: errors.New("database unavailable")}
		checkCode(tc.method+" internal", tc.call(), codes.Internal)
	}
}
