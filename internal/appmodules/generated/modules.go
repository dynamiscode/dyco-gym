package generated

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/dynamiscode/dyco-gym/internal/appmodules/base"
	"github.com/dynamiscode/dyco-gym/internal/bootstrap"
	"github.com/dynamiscode/dyco-gym/internal/httpapi"
	"github.com/dynamiscode/dyco-gym/internal/i18n"
	"github.com/dynamiscode/dyco-gym/internal/identity"
	identityusecases "github.com/dynamiscode/dyco-gym/internal/identity/usecases"
	appmail "github.com/dynamiscode/dyco-gym/internal/platform/mail"
	"github.com/dynamiscode/dyco-gym/internal/platform/publiclimits"
	"github.com/dynamiscode/dyco-gym/internal/realtime"
	"github.com/dynamiscode/dyco-gym/internal/uiapi"
	"github.com/dynamiscode/dyco-gym/internal/usecases"
	"github.com/dynamiscode/dyco-gym/internal/platform/config"
	"github.com/dynamiscode/dyco-gym/internal/platform/database"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/core"
	coremigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/core/migrations"
	"github.com/dynamiscode/dyco-gym/internal/managementinput"
	domainlistviews "github.com/dynamiscode/dyco-gym/internal/listviews"
	domainscheduling "github.com/dynamiscode/dyco-gym/internal/scheduling"
	domainwebhooks "github.com/dynamiscode/dyco-gym/internal/webhooks"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/ai"
	aimigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/ai/migrations"
	"github.com/dynamiscode/dyco-gym/internal/assistant"
	"github.com/dynamiscode/dyco-gym/internal/assistantrefs"
	domainworkspaceai "github.com/dynamiscode/dyco-gym/internal/workspaceai"
	"github.com/dynamiscode/dyco-gym/internal/usecases/assistantadapter"

	"github.com/dynamiscode/dyco-gym/internal/appmodules/agent"
	"github.com/dynamiscode/dyco-gym/internal/mcpserver"
	"github.com/dynamiscode/dyco-gym/internal/usecases/mcpadapter"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/clients"
	clientsmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/clients/migrations"
	domainclients "github.com/dynamiscode/dyco-gym/internal/clients"
	domainengagement "github.com/dynamiscode/dyco-gym/internal/engagement"
	"github.com/dynamiscode/dyco-gym/internal/workspacesettings"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/catalog"
	catalogmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/catalog/migrations"
	domaincatalog "github.com/dynamiscode/dyco-gym/internal/catalog"
	groupsessionmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/groupsessions/migrations"
	groupcatalog "github.com/dynamiscode/dyco-gym/internal/scheduling/catalog"
	catalogclients "github.com/dynamiscode/dyco-gym/internal/appmodules/catalog/clients"
	catalogclientmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/catalog/clients/migrations"
	domainbookings "github.com/dynamiscode/dyco-gym/internal/scheduling/catalog/clients"
	domainnotifications "github.com/dynamiscode/dyco-gym/internal/notifications"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/files"
	filesmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/files/migrations"
	domainfiles "github.com/dynamiscode/dyco-gym/internal/files"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/transactions"
	transactionmigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/transactions/migrations"
	domaintransactions "github.com/dynamiscode/dyco-gym/internal/transactions"
	"github.com/dynamiscode/dyco-gym/internal/appmodules/finance"
	financemigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/finance/migrations"
	domainfinance "github.com/dynamiscode/dyco-gym/internal/finance"
	"github.com/dynamiscode/dyco-gym/internal/platform/secretbox"
	inventorymigrations "github.com/dynamiscode/dyco-gym/internal/appmodules/inventory/migrations"
	"github.com/dynamiscode/dyco-gym/internal/inventory"
)

func Compose(baseServices *base.Services, agentConfig config.AgentConfig, filesConfig config.FilesConfig, clientsConfig config.ClientsConfig, aiConfig config.AIConfig) error {
	catalogServices, err := catalog.Compose(baseServices)
	if err != nil {
		return err
	}
	coreServices, err := core.Compose(baseServices)
	if err != nil {
		return err
	}
	coreServices.Portability.AddSource(coreServices.Scheduling)
	catalog.AttachPortability(catalogServices, coreServices.Portability)
	coreServices.Portability.AddSource(catalogServices.Scheduling)
	coreServices.Portability.AddSource(groupcatalog.GroupExportSource{Service: catalogServices.Scheduling})

	aiServices, err := ai.Compose(baseServices, aiConfig)
	if err != nil {
		return err
	}

	fileServices, err := files.Compose(baseServices, filesConfig)
	if err != nil {
		return err
	}
	coreServices.Portability.AddSource(fileServices.Files)
	clientServices, err := clients.Compose(baseServices, coreServices, clientsConfig)
	if err != nil {
		return err
	}
	files.AttachEngagement(clientServices.Engagement, fileServices.Files)
	clientCatalogScheduling, err := catalogclients.Compose(baseServices, coreServices, catalogServices, clientServices)
	if err != nil {
		return err
	}
	coreServices.Portability.AddSource(clientCatalogScheduling)
	coreServices.Portability.AddSource(clientServices.Intake)
	scheduleList := catalogclients.NewScheduleListAdapter(clientCatalogScheduling)
	if err := catalog.Register(baseServices, catalogServices, scheduleList); err != nil {
		return err
	}

	transactionServices, err := transactions.Compose(baseServices)
	if err != nil {
		return err
	}
	coreServices.Portability.AddSource(transactionServices.Transactions)
	clientServices.Clients.SetOnboardingPaymentSource(transactionServices.Transactions)
	financeService := finance.Compose(baseServices)
	if err := financeService.ConfigureReceivableReminders(baseServices.Jobs, clientServices.Clients); err != nil {
		return err
	}
	if err := baseServices.Jobs.Register(domainfinance.ReceivableReminderJobKind, financeService.ReceivableReminderHandler()); err != nil {
		return err
	}
	coreServices.Portability.AddSource(financeService)
	stripeKeys := secretbox.New(baseServices.Config.Encryption.Keys, baseServices.Config.Encryption.Primary)
	stripeService := domainfinance.NewStripeService(baseServices.DB, baseServices.Identity, &stripeKeys)
	coreServices.Portability.AddSource(stripeService)
	inventoryService := inventory.NewService(baseServices.DB, baseServices.Identity)
	coreServices.Portability.AddSource(inventoryService)

	useCaseRegistry := usecases.NewRegistry()
	for _, declaration := range identity.PermissionDeclarations() {
		if err := useCaseRegistry.DeclarePermission(declaration); err != nil {
			return fmt.Errorf("declare permission %q: %w", declaration.Permission, err)
		}
	}
	workspaceSettings := workspacesettings.NewService(baseServices.Identity, clientServices.Engagement, clientCatalogScheduling)
	groups := []struct {
		name string
		load func() ([]*usecases.Descriptor, error)
	}{
		{"transaction assistant use cases", transactionServices.Transactions.AssistantUseCases},
		{"currency assistant use cases", coreServices.Currency.AssistantUseCases},
		{"client use cases", clientServices.Clients.UseCases},
		{"reply source use cases", clientServices.ReplySources.UseCases},
		{"engagement use cases", clientServices.Engagement.UseCases},
		{"additional engagement use cases", clientServices.Engagement.AdditionalUseCases},
		{"engagement action use cases", clientServices.Engagement.ActionUseCases},
		{"file use cases", fileServices.Files.UseCases},
		{"catalog use cases", catalogServices.Catalog.UseCases},
		{"scheduling use cases", coreServices.Scheduling.UseCases},
		{"clients catalog scheduling use cases", clientCatalogScheduling.UseCases},
		{"workspace AI use cases", aiServices.Settings.UseCases},
		{"workspace AI management use cases", func() ([]*usecases.Descriptor, error) {
			return aiServices.Settings.ManagementUseCases(aiServices.Providers, aiServices.Catalog)
		}},
		{"assistant use cases", aiServices.Assistant.UseCases},
		{"identity use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.UseCases(baseServices.Identity)
		}},
		{"account use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.AccountUseCases(baseServices.Identity)
		}},
		{"invitation token use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.InvitationTokenUseCases(baseServices.Identity)
		}},
		{"workspace email use cases", coreServices.Mailer.UseCases},
		{"intake use cases", clientServices.Intake.UseCases},
		{"list view use cases", func() ([]*usecases.Descriptor, error) {
			return coreServices.ListViews.UseCases(coreServices.ListPreferences, clientServices.Clients)
		}},
		{"webhook use cases", coreServices.Webhooks.UseCases},
		{"workspace settings use cases", workspaceSettings.UseCases},
		{"workspace lifecycle use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.WorkspaceLifecycleUseCases(baseServices.Identity)
		}},
		{"managed workspace use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.ManagedWorkspaceUseCases(baseServices.Identity)
		}},
		{"managed connection use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.ManagedConnectionUseCases(coreServices.Mailer)
		}},
		{"portability use cases", coreServices.Portability.UseCases},
		{"notification use cases", func() ([]*usecases.Descriptor, error) {
			return domainnotifications.UseCases(baseServices.Identity)
		}},
	}
	registered := make(map[string][]*usecases.Descriptor, len(groups))
	for _, group := range groups {
		descriptors, err := group.load()
		if err != nil {
			return err
		}
		registered[group.name] = descriptors
		for _, descriptor := range descriptors {
			if err := useCaseRegistry.Register(descriptor); err != nil {
				return err
			}
		}
	}
	batchGroups := []struct {
		name    string
		parents []*usecases.Descriptor
		load    func([]*usecases.Descriptor) ([]*usecases.Descriptor, error)
	}{
		{"client batch use cases", registered["client use cases"], domainclients.BatchUseCases},
		{"engagement batch use cases", append(append(append([]*usecases.Descriptor(nil), registered["engagement use cases"]...), registered["additional engagement use cases"]...), registered["engagement action use cases"]...), domainengagement.BatchUseCases},
		{"catalog batch use cases", registered["catalog use cases"], domaincatalog.BatchUseCases},
		{"scheduling batch use cases", registered["scheduling use cases"], domainscheduling.BatchUseCases},
		{"bookings batch use cases", registered["clients catalog scheduling use cases"], domainbookings.BatchUseCases},
		{"transaction batch use cases", registered["transaction assistant use cases"], domaintransactions.BatchUseCases},
		{"file batch use cases", registered["file use cases"], domainfiles.BatchUseCases},
		{"identity batch use cases", registered["identity use cases"], identityusecases.BatchUseCases},
		{"management batch use cases", append(append(append([]*usecases.Descriptor(nil), registered["workspace lifecycle use cases"]...), registered["managed workspace use cases"]...), registered["managed connection use cases"]...), managementinput.BatchUseCases},
		{"workspace AI batch use cases", append(append([]*usecases.Descriptor(nil), registered["workspace AI use cases"]...), registered["workspace AI management use cases"]...), domainworkspaceai.BatchUseCases},
		{"webhook batch use cases", registered["webhook use cases"], domainwebhooks.BatchUseCases},
		{"list view batch use cases", registered["list view use cases"], domainlistviews.BatchUseCases},
		{"notification batch use cases", registered["notification use cases"], domainnotifications.BatchUseCases},
	}
	for _, group := range batchGroups {
		descriptors, err := group.load(group.parents)
		if err != nil {
			return err
		}
		for _, descriptor := range descriptors {
			if err := useCaseRegistry.Register(descriptor); err != nil {
				return err
			}
		}
	}
	baseServices.Identity.SetPermissionCatalog(useCaseRegistry.RoleCatalog())
	exposure, err := usecases.LoadExposureFromEnv(os.LookupEnv)
	if err != nil {
		return err
	}
	idempotencyStore, err := usecases.NewSQLIdempotencyStore(baseServices.DB, baseServices.Config.Database.Driver, nil)
	if err != nil {
		return err
	}
	auditSink, err := usecases.NewSQLAuditSink(baseServices.DB, baseServices.Config.Database.Driver, nil)
	if err != nil {
		return err
	}
	useCaseKernel, err := usecases.NewKernel(useCaseRegistry, baseServices.Identity,
		usecases.WithExposure(exposure),
		usecases.WithIdempotencyStore(idempotencyStore, 24*time.Hour),
		usecases.WithAuditSink(auditSink),
	)
	if err != nil {
		return err
	}
	assistantToolsAdapter, err := assistantadapter.New(useCaseRegistry, useCaseKernel, exposure)
	if err != nil {
		return err
	}
	aiServices.Assistant.RegisterTools(assistantToolsAdapter.Tools()...)
	if err := httpapi.MountUseCaseAPIRoutes(baseServices.Router, useCaseRegistry, useCaseKernel, exposure); err != nil {
		return err
	}
	mcpUseCaseAdapter, err := mcpadapter.New(useCaseRegistry, useCaseKernel, exposure, nil)
	if err != nil {
		return err
	}
	aiServices.Settings.SetUnrestrictedCatalog(aiServices.Assistant.RegisteredTools)
	aiServices.Settings.SetUnrestrictedCatalogFixture(unrestrictedActivationFixture())
	referenceResolver := assistantrefs.NewResolver()
	clientServices.Clients.RegisterAssistantReferences(referenceResolver)
	clientServices.Engagement.RegisterAssistantReferences(referenceResolver)
	fileServices.Files.RegisterAssistantReferences(referenceResolver)
	transactionServices.Transactions.RegisterAssistantReferences(referenceResolver)
	aiServices.Assistant.SetReferenceResolver(assistant.NewReferenceResolver(referenceResolver))
	agentServices, err := agent.Compose(baseServices, coreServices, agentConfig)
	if err != nil {
		return err
	}
	if err := agent.ComposeClients(agentServices, clientServices.Clients); err != nil {
		return err
	}
	if err := agent.ComposeTransactions(agentServices, transactionServices.Transactions); err != nil {
		return err
	}
	if err := agent.AddMCPOptions(agentServices, mcpserver.WithUseCases(mcpUseCaseAdapter)); err != nil {
		return err
	}
	if err := agent.Register(baseServices, agentServices); err != nil {
		return err
	}
	catalog, err := i18n.New()
	if err != nil {
		return err
	}
	streams := realtime.New(baseServices.Identity, baseServices.Config.HTTP)
	if err := baseServices.Router.Handle("/notifications/events", http.HandlerFunc(streams.Notifications)); err != nil {
		return err
	}
	if err := baseServices.Router.Handle("/workspaces/{workspaceId}/clients/events", streams.Clients(clientServices.Clients)); err != nil {
		return err
	}

	opts := []uiapi.Option{
		uiapi.WithUseCaseExposure(func(id string) bool {
			descriptor, ok := useCaseRegistry.Get(id)
			return ok && exposure.Allows(useCaseRegistry, descriptor, usecases.SurfacePrivateUI)
		}),
		uiapi.WithRealtime(streams.Notifications, streams.Clients(clientServices.Clients)),
		uiapi.WithPublicLimits(publiclimits.New(baseServices.DB, baseServices.Config.Database.Driver)),
		uiapi.WithSetupToken(baseServices.Config.Bootstrap.SetupToken),
		uiapi.WithOIDC(baseServices.OIDC),
		uiapi.WithPasswordResetDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL),
		uiapi.WithPresetInvitationDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL, appmail.Enabled(baseServices.Mailer)),
		uiapi.WithInvitationDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL),
		uiapi.WithManagedConnections(coreServices.Mailer),
		uiapi.WithWebhooks(coreServices.Webhooks),
		uiapi.WithWorkspaceEmail(coreServices.Mailer),
		uiapi.WithAI(aiServices.Settings),
		uiapi.WithAIManagement(aiServices.Catalog, aiServices.Providers),
		uiapi.WithAssistant(aiServices.Assistant, aiConfig.WorkerServiceCredential),
		uiapi.WithWorkspaceExport(coreServices.Portability),
		uiapi.WithGroupScheduling(catalogServices.Scheduling),
		uiapi.WithFollowUps(clientCatalogScheduling),

		uiapi.WithProvisioningPublicURL(baseServices.Config.PublicURL),
		uiapi.WithCurrencySettings(coreServices.Currency),
		uiapi.WithListViews(coreServices.ListViews, coreServices.ListPreferences),
		uiapi.WithRoleDetail(baseServices.Identity),
		uiapi.WithFiles(fileServices.Files),
		uiapi.WithIntake(clientServices.Intake),
		uiapi.WithNewClient(clientServices.Clients),
		uiapi.WithClientsList(clientServices.Clients),
		uiapi.WithClientDetail(clientServices.Clients),
		uiapi.WithClientFields(clientServices.Clients),
		uiapi.WithNewEngagement(clientServices.Engagement, clientServices.Clients),
		uiapi.WithEngagementsList(clientServices.Engagement),
		uiapi.WithEngagementDetail(clientServices.Engagement, clientServices.Clients, fileServices.Files),
		uiapi.WithCatalog(catalogServices.Catalog, coreServices.Currency),
		uiapi.WithInventory(inventoryService),
		uiapi.WithPaymentMethods(transactionServices.Transactions),
		uiapi.WithTransactionSettings(transactionServices.Transactions),
		uiapi.WithExpenseCategories(transactionServices.Transactions),
		uiapi.WithTransactions(transactionServices.Transactions, clientServices.Clients),
		uiapi.WithFinanceAccounts(financeService),
		uiapi.WithFinancePosition(financeService),
		uiapi.WithDebts(financeService),
		uiapi.WithReceivables(financeService),
		uiapi.WithSuppliers(financeService),
		uiapi.WithPayables(financeService),
		uiapi.WithExpectedExpenses(financeService),
		uiapi.WithReminderAuthority(clientCatalogScheduling),
		uiapi.WithScheduling(coreServices.Scheduling, catalogServices.Scheduling, clientCatalogScheduling, catalogServices.Catalog),
	}
	if agentConfig.MCP.OAuthBuiltIn {
		opts = append(opts, uiapi.WithMCPOAuth(agentConfig.MCP.OAuthResourceURL))
	}
	if os.Getenv("STRIPE_INTAKE_ENABLED") == "1" {
		opts = append(opts, uiapi.WithStripe(stripeService))
		if err := baseServices.Router.Handle("POST /webhooks/stripe/{endpointToken}", stripeWebhook(stripeService)); err != nil {
			return err
		}
	}
	handler := uiapi.NewWithEngagement(baseServices.Identity, clientServices.Engagement, baseServices.Config.PrivateUIServiceCredential, baseServices.Config.PublicURL, opts...)
	uiMux := http.NewServeMux()
	uiMux.Handle("/_internal/ui/v1/", handler)
	if err := base.MountUseCasePrivateUIRoutes(baseServices, useCaseRegistry, useCaseKernel, exposure, uiMux); err != nil {
		return err
	}
	if err := baseServices.Router.Handle("/_internal/ui/v1/", uiMux); err != nil {
		return err
	}
	return nil
}

func Migrations() []database.MigrationSource {
	return []database.MigrationSource{
		coremigrations.Migrations(),
		aimigrations.Migrations(),

		catalogmigrations.Migrations(),
		filesmigrations.Migrations(),
		clientsmigrations.Migrations(),
		catalogclientmigrations.Migrations(),
		groupsessionmigrations.Migrations(),
		transactionmigrations.Migrations(),
		financemigrations.Migrations(),
		inventorymigrations.Migrations(),
	}
}

func Plan(agentConfig config.AgentConfig, filesConfig config.FilesConfig, clientsConfig config.ClientsConfig, aiConfig config.AIConfig) bootstrap.Plan {
	return bootstrap.Plan{
		Migrations: Migrations(),
		Compose: func(baseServices *base.Services) error {
			return Compose(baseServices, agentConfig, filesConfig, clientsConfig, aiConfig)
		},
	}
}
