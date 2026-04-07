package main

import (
	"L3.5/migrations"
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/retry"
	"os"
	"os/signal"
	"syscall"
	"time"

	"L3.5/internal/config"
	"L3.5/internal/handler"
	"L3.5/internal/logger"
	"L3.5/internal/repository"
	"L3.5/internal/service"
	"github.com/wb-go/wbf/dbpg/pgx-driver/transaction"
	"github.com/wb-go/wbf/ginext"
)

func main() {
	cfg, err := config.Load()
	if err != nil {

		os.Exit(1)
	}
	log.Info().Msg("Provided DSN from cfg: " + cfg.PostgresDSN)

	if _, err := os.Stat("/app/configs/config.yml"); err != nil {
		log.Error().Msgf("Config file not found: %v", err)
	}

	if err := logger.Init(cfg.LogLevel, "booking-service", "dev"); err != nil {
		panic(err)
	}
	log := logger.Ctx(context.Background())

	repo, err := repository.New(cfg.PostgresDSN, log)
	if err != nil {
		log.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}
	defer repo.Close()

	sqlDB, err := sql.Open("postgres", cfg.PostgresDSN)
	if err != nil {
		log.Error("failed to open sql db for migrations", "error", err)
		log.Error("Migration DB connection failed")
		os.Exit(1)
	}
	if err := migrations.Apply(sqlDB); err != nil {
		log.Error("failed to apply migrations", "error", err)
		log.Error("Migrations failed")
	}
	sqlDB.Close()

	var db *pgxdriver.Postgres
	strategy := retry.Strategy{
		Attempts: 10,
		Delay:    1 * time.Second,
		Backoff:  2.0,
	}
	err = retry.Do(func() error {
		db, err = pgxdriver.New(cfg.PostgresDSN, log,
			pgxdriver.MaxPoolSize(20),
			pgxdriver.MaxConnAttempts(1),
		)
		return err
	}, strategy)
	if err != nil {
		log.Error("Failed to connect to database after retries", "error", err)
		log.Error("DB connection failed")
	}
	defer db.Close()

	txMan, err := transaction.NewManager(repo.DB(), log,
		transaction.MaxAttempts(3),
		transaction.BaseRetryDelay(100*time.Millisecond),
		transaction.MaxRetryDelay(1*time.Second),
	)
	if err != nil {
		log.Error("failed to create tx manager", "error", err)
		os.Exit(1)
	}

	bookingService := service.NewBookingService(repo, log, txMan)
	handlers := handler.NewHandler(bookingService, log)

	router := ginext.New("debug")
	router.LoadHTMLGlob("web/*.html")
	handlers.RegisterRoutes(router)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		ticker := time.NewTicker(time.Duration(cfg.CleanupInterval) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				log.Info("running cleanup of expired bookings")
				if err := bookingService.CancelBookings(ctx); err != nil {
					log.Error("cleanup failed", "error", err)
				}
			}
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Info("shutting down...")
		cancel()
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}()

	if err := router.Run(":" + cfg.HTTPServerPort); err != nil {
		log.Error("server failed", "error", err)
	}
}
