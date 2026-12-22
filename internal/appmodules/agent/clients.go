package agent

import (
	"fmt"

	"github.com/dynamiscode/dyco-gym/internal/clients"
	"github.com/dynamiscode/dyco-gym/internal/mcpserver"
)

func ComposeClients(services *Services, clientService *clients.Service) error {
	if services == nil {
		return fmt.Errorf("compose Agent clients: nil services")
	}
	services.options = append(services.options, mcpserver.WithClients(clientService))
	return nil
}
