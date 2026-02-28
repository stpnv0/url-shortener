package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"github.com/stpnv0/Shortener/internal/cache"
	"github.com/stpnv0/Shortener/internal/config"
	"github.com/stpnv0/Shortener/internal/handler"
	"github.com/stpnv0/Shortener/internal/repository"
	"github.com/stpnv0/Shortener/internal/router"
	"github.com/stpnv0/Shortener/internal/service"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/logger"
	"github.com/wb-go/wbf/retry"
)

const (
	clickWorkerBuffer = 10_000
	clickWorkerCount  = 4
	migrationsDir     = "migrations"
)

type App struct {
	log         logger.Logger
	httpServer  *http.Server
	db          *dbpg.DB
	redisCache  *cache.RedisCache
	clickWorker *service.ClickWorker
}

func New(cfg *config.Config) (*App, error) {
	log, err := logger.InitLogger(
		cfg.Logger.LogEngine(),
		"Shortener",
		cfg.Gin.Mode,
		logger.WithLevel(cfg.Logger.LogLevel()),
	)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	dsn := cfg.Postgres.DSN()

	if err = runMigrations(dsn, log); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	db, err := dbpg.New(
		dsn,
		nil,
		&dbpg.Options{
			MaxOpenConns:    cfg.Postgres.MaxOpenConns,
			MaxIdleConns:    cfg.Postgres.MaxIdleConns,
			ConnMaxLifetime: cfg.Postgres.ConnMaxLifetime,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	if err = db.Master.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	retryStrategy := retry.Strategy{
		Attempts: cfg.Retry.Attempts,
		Delay:    cfg.Retry.Delay,
		Backoff:  cfg.Retry.Backoff,
	}

	redisCache := cache.NewCache(
		cfg.Redis.Address,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.CacheTTL,
		retryStrategy,
	)
	if err = redisCache.Ping(context.Background()); err != nil {
		log.LogAttrs(context.Background(), logger.WarnLevel,
			"redis is unreachable — caching disabled until reconnect",
			logger.String("error", err.Error()),
		)
	}

	linkRepo := repository.NewLinkRepository(db, retryStrategy)
	clickRepo := repository.NewClickRepository(db, retryStrategy)

	linkSvc := service.NewLinkService(linkRepo, redisCache, cfg.Server.BaseURL, log)
	analyticsSvc := service.NewAnalyticsService(clickRepo, linkSvc)

	clickWorker := service.NewClickWorker(analyticsSvc, clickWorkerBuffer, clickWorkerCount, log)

	linkHandler := handler.NewLinkHandler(linkSvc, log)
	redirectHandler := handler.NewRedirectHandler(linkSvc, clickWorker, log)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsSvc, log)

	r := router.InitRouter(cfg.Gin.Mode, linkHandler, redirectHandler, analyticsHandler)

	return &App{
		log:         log,
		db:          db,
		redisCache:  redisCache,
		clickWorker: clickWorker,
		httpServer: &http.Server{
			Addr:         ":" + cfg.Server.Port,
			Handler:      r,
			ReadTimeout:  cfg.Server.ReadTimeout,
			WriteTimeout: cfg.Server.WriteTimeout,
			IdleTimeout:  cfg.Server.IdleTimeout,
		},
	}, nil
}

// Run запускает HTTP-сервер
func (a *App) Run() error {
	a.log.LogAttrs(context.Background(), logger.InfoLevel, "starting HTTP server",
		logger.String("addr", a.httpServer.Addr),
	)

	if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}

// Shutdown корректно останавливает все компоненты
func (a *App) Shutdown(ctx context.Context) {
	a.log.Info("shutting down application…")

	if err := a.httpServer.Shutdown(ctx); err != nil {
		a.log.LogAttrs(ctx, logger.ErrorLevel, "http server shutdown error",
			logger.String("error", err.Error()),
		)
	}

	a.clickWorker.Shutdown(ctx)

	if a.redisCache != nil {
		if err := a.redisCache.Close(ctx); err != nil {
			a.log.LogAttrs(ctx, logger.ErrorLevel, "failed to close Redis",
				logger.String("error", err.Error()),
			)
		}
	}

	if a.db != nil {
		if err := a.db.Master.Close(); err != nil {
			a.log.LogAttrs(ctx, logger.ErrorLevel, "failed to close master DB",
				logger.String("error", err.Error()),
			)
		}
		for i, slave := range a.db.Slaves {
			if err := slave.Close(); err != nil {
				a.log.LogAttrs(ctx, logger.ErrorLevel, "failed to close slave DB",
					logger.String("error", err.Error()),
					logger.Int("slave_index", i),
				)
			}
		}
	}

	a.log.Info("application stopped")
}

// runMigrations применяет миграции через goose.
func runMigrations(dsn string, log logger.Logger) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()

	if err = goose.Up(db, migrationsDir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	log.Info("migrations applied successfully")
	return nil
}
