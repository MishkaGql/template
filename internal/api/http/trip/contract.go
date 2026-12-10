package trip

import applicationTrip "github.com/MishkaGql/template/internal/core/application/trip"

//go:generate go tool mockgen -source=contract.go -destination=mocks_test.go -package=trip

type Service interface {
	applicationTrip.UseCases
}
