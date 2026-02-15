package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"github.com/stpnv0/Shortener/internal/cache"
	"github.com/stpnv0/Shortener/internal/config"
	"github.com/stpnv0/Shortener/internal/handler"
	"github.com/stpnv0/Shortener/internal/repository"
	"github.com/stpnv0/Shortener/internal/router"
	"github.com/stpnv0/Shortener/internal/service"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/zlog"
)

const (
	clickWorkerBuffer = 10_000
	clickWorkerCount  = 4
	migrationsDir     = "migrations"
	readTimeout       = 10 * time.Second
	writeTimeout      = 15 * time.Second
	idleTimeout       = 60 * time.Second
)

type App struct {
	httpServer  *http.Server
	db          *dbpg.DB
	redisCache  *cache.RedisCache
	clickWorker *service.ClickWorker
}

func New(cfg *config.Config) (*App, error) {
	if err := runMigrations(cfg.Database.MasterDSN); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	db, err := dbpg.New(
		cfg.Database.MasterDSN,
		nil,
		&dbpg.Options{
			MaxOpenConns: cfg.Database.MaxOpenConns,
			MaxIdleConns: cfg.Database.MaxIdleConns,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	if err = db.Master.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	redisCache := cache.NewCache(
		cfg.Redis.Address,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.CacheTTL,
	)
	if err = redisCache.Ping(context.Background()); err != nil {
		zlog.Logger.Warn().Err(err).Msg("redis is unreachable — caching disabled until reconnect")
	}

	linkRepo := repository.NewLinkRepository(db)
	clickRepo := repository.NewClickRepository(db)

	linkSvc := service.NewLinkService(linkRepo, redisCache, cfg.Server.BaseURL)
	analyticsSvc := service.NewAnalyticsService(clickRepo, linkSvc)

	clickWorker := service.NewClickWorker(analyticsSvc, clickWorkerBuffer, clickWorkerCount)

	linkHandler := handler.NewLinkHandler(linkSvc)
	redirectHandler := handler.NewRedirectHandler(linkSvc, clickWorker)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsSvc)

	r := router.InitRouter(linkHandler, redirectHandler, analyticsHandler)

	return &App{
		db:          db,
		redisCache:  redisCache,
		clickWorker: clickWorker,
		httpServer: &http.Server{
			Addr:         ":" + cfg.Server.Port,
			Handler:      r,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
			IdleTimeout:  idleTimeout,
		},
	}, nil
}

// Run запускает HTTP-сервер
func (a *App) Run() error {
	zlog.Logger.Info().Str("addr", a.httpServer.Addr).Msg("starting HTTP server")

	if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}

// Shutdown корректно останавливает все компоненты
func (a *App) Shutdown(ctx context.Context) {
	zlog.Logger.Info().Msg("shutting down application…")

	// HTTP
	if err := a.httpServer.Shutdown(ctx); err != nil {
		zlog.Logger.Error().Err(err).Msg("http server shutdown error")
	}

	// Click worker
	a.clickWorker.Shutdown(ctx)

	// cache
	if a.redisCache != nil {
		if err := a.redisCache.Close(ctx); err != nil {
			zlog.Logger.Error().Err(err).Msg("failed to close Redis")
		}
	}

	// db
	if a.db != nil {
		if err := a.db.Master.Close(); err != nil {
			zlog.Logger.Error().Err(err).Msg("failed to close master DB")
		}
		for i, slave := range a.db.Slaves {
			if err := slave.Close(); err != nil {
				zlog.Logger.Error().Err(err).Int("slave_index", i).Msg("failed to close slave DB")
			}
		}
	}

	zlog.Logger.Info().Msg("application stopped")
}

// runMigrations применяет миграции через goose.
// Использует отдельное соединение, которое закрывается после.
func runMigrations(dsn string) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()

	if err = goose.Up(db, migrationsDir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	zlog.Logger.Info().Msg("migrations applied successfully")
	return nil
}
