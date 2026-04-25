// Package app initializes and wires the application dependencies.
package app

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/logger"
	"wb-l3.7/internal/config"
	"wb-l3.7/internal/infra/postgres"
	"wb-l3.7/internal/infra/tokens"
	"wb-l3.7/internal/infra/transaction"
	logg "wb-l3.7/internal/logger"
	"wb-l3.7/internal/middleware"
	repohistory "wb-l3.7/internal/repository/history"
	repoitems "wb-l3.7/internal/repository/item"
	reposession "wb-l3.7/internal/repository/session"
	repouser "wb-l3.7/internal/repository/user"
	svchistory "wb-l3.7/internal/service/history"
	svcitems "wb-l3.7/internal/service/items"
	svcuser "wb-l3.7/internal/service/user"
	"wb-l3.7/internal/transport"
	authhandler "wb-l3.7/internal/transport/http/handler/auth"
	historyhandler "wb-l3.7/internal/transport/http/handler/history"
	itemshandler "wb-l3.7/internal/transport/http/handler/items"
)

// App wires together the application's configuration, infrastructure,
// repositories, services, and HTTP server.
type App struct {
	Config       *config.Config
	Logger       *logger.ZerologAdapter
	Repositories *Repositories
	Services     *Services
	Server       *transport.Server
}

// Repositories groups all repository dependencies used by the application.
type Repositories struct {
	Users   *repouser.User
	Items   *repoitems.Item
	History *repohistory.History
	Session *reposession.Session
}

// Services groups all service dependencies used by the application.
type Services struct {
	Users   *svcuser.Service
	Items   *svcitems.Service
	History *svchistory.Service
}

// New builds the application container.
func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load("./configs/config.yml")
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log := logg.New(cfg)

	pgPool, err := postgres.New(cfg.Postgres.ConnectionURL, log)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	tm, err := transaction.NewManager(pgPool, log)
	if err != nil {
		return nil, fmt.Errorf("create transaction manager: %w", err)
	}

	// Initialize Repositories
	repos := &Repositories{
		Users:   repouser.New(pgPool),
		Items:   repoitems.New(pgPool, tm),
		History: repohistory.New(pgPool),
		Session: reposession.NewSession(pgPool.Pool),
	}

	// Infrastructure Helpers
	jwtMaker := tokens.NewManager(&cfg.Auth)

	// Initialize Services
	svcs := &Services{
		Users:   svcuser.NewService(repos.Users, repos.Session, jwtMaker, cfg, log),
		Items:   svcitems.NewItemService(repos.Items),
		History: svchistory.New(repos.History),
	}

	// Middleware container
	mw := middleware.NewContainer(repos.Users, log)

	// Initialize Handlers
	handlers := transport.Handlers{
		Auth:    authhandler.New(svcs.Users, log),
		Items:   itemshandler.New(svcs.Items, log),
		History: historyhandler.New(svcs.History, log),
	}

	router := transport.NewRouter(handlers, &cfg.Auth, mw)
	server := transport.New(cfg, log, router)

	return &App{
		Config:       cfg,
		Logger:       log,
		Repositories: repos,
		Services:     svcs,
		Server:       server,
	}, nil
}

// Run starts the HTTP server.
func (a *App) Run(ctx context.Context) error {
	a.Logger.LogAttrs(ctx, logger.InfoLevel, "starting server", logger.String("port", a.Config.HTTP.Port))
	return a.Server.Run(ctx)
}
