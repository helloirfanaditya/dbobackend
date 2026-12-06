package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"dbobackend/internal/config"
	"dbobackend/internal/middleware"
	"dbobackend/internal/platform/database"
	"dbobackend/internal/platform/logger"
	"dbobackend/internal/platform/redis"
	"dbobackend/internal/route"

	_ "dbobackend/docs"

	"github.com/gin-gonic/gin"
	"github.com/gookit/slog"
	goredis "github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

const (
	startupTimeout  = 5 * time.Second
	shutdownTimeout = 10 * time.Second
)

func Run(ctx context.Context) error {
	cfg := config.NewConfig()
	log := logger.New(cfg.App.LogLevel, cfg.App.Mode)

	var cleanups []func() error
	defer runCleanups(log, &cleanups)

	db, err := openDatabase(cfg, log, &cleanups)
	if err != nil {
		return err
	}

	rdb, err := openRedis(ctx, cfg, log, &cleanups)
	if err != nil {
		return err
	}

	srv := newHTTPServer(cfg, log, db, rdb)

	return serve(ctx, log, srv)
}

func openDatabase(cfg *config.Config, log *slog.Logger, cleanups *[]func() error) (*gorm.DB, error) {
	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	*cleanups = append(*cleanups, func() error { return database.Close(db) })
	log.Info("postgres connected")
	return db, nil
}

func openRedis(ctx context.Context, cfg *config.Config, log *slog.Logger, cleanups *[]func() error) (*goredis.Client, error) {
	rdb := redis.NewClient(cfg.Redis)
	*cleanups = append(*cleanups, rdb.Close)

	pingCtx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()
	if err := redis.Ping(pingCtx, rdb); err != nil {
		return nil, fmt.Errorf("redis: %w", err)
	}
	log.Info("redis connected")
	return rdb, nil
}

func newHTTPServer(cfg *config.Config, log *slog.Logger, db *gorm.DB, redisClient *goredis.Client) *http.Server {
	if cfg.App.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery(log), middleware.RequestLogger(log))
	// TODO: add route module here
	route.RegisterRoutes(r, db, redisClient, cfg, log)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.App.Port),
		Handler: r,
	}
}

func serve(ctx context.Context, log *slog.Logger, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	log.Infof("app ready (addr=%s)", srv.Addr)

	select {
	case <-ctx.Done():
		log.Infof("shutdown started: %v", ctx.Err())
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("http server: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.WithData(slog.M{"err": err}).Error("http shutdown failed")
	}

	log.Info("shutdown complete")
	return nil
}

func runCleanups(log *slog.Logger, cleanups *[]func() error) {
	for i := len(*cleanups) - 1; i >= 0; i-- {
		if err := (*cleanups)[i](); err != nil {
			log.WithData(slog.M{"err": err}).Error("cleanup failed")
		}
	}
}
