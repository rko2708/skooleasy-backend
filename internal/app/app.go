package app

import (
	"context"
	"net/http"
	"time"

	"github.com/skooleasy/skooleasy-backend/internal/config"
	"github.com/skooleasy/skooleasy-backend/internal/httpserver"
	"github.com/skooleasy/skooleasy-backend/internal/platform/database"
)

type App struct {
	config config.Config
	db     *database.DB
	server *http.Server
}

func New(cfg config.Config) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return nil, err
	}

	handler := httpserver.New(cfg, db)

	return &App{
		config: cfg,
		db:     db,
		server: &http.Server{
			Addr:    cfg.HTTPAddress,
			Handler: handler,
		},
	}, nil
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}

func (a *App) Close(ctx context.Context) error {
	if a.db != nil {
		return a.db.Close(ctx)
	}

	return nil
}
