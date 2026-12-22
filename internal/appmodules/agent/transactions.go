package agent

import (
	"fmt"

	"github.com/dynamiscode/dyco-gym/internal/mcpserver"
	"github.com/dynamiscode/dyco-gym/internal/transactions"
)

func ComposeTransactions(services *Services, transactionsService *transactions.Service) error {
	if services == nil {
		return fmt.Errorf("compose Agent transactions: nil services")
	}
	services.options = append(services.options, mcpserver.WithTransactions(transactionsService))
	return nil
}
