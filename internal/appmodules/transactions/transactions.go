package transactions

import (
	"fmt"

	"github.com/dynamiscode/dyco-gym/internal/appmodules/base"
	httptransactions "github.com/dynamiscode/dyco-gym/internal/httpapi/transactions"
	apptransactions "github.com/dynamiscode/dyco-gym/internal/transactions"
)

type Services struct {
	Transactions *apptransactions.Service
}

func Compose(shared *base.Services) (*Services, error) {
	if shared == nil {
		return nil, fmt.Errorf("compose transactions: nil base services")
	}

	service := apptransactions.NewService(shared.DB, shared.Identity)
	if err := httptransactions.Register(shared.Router, service); err != nil {
		return nil, fmt.Errorf("compose transactions HTTP: %w", err)
	}
	return &Services{Transactions: service}, nil
}
