package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tb_fraud_rules/internal/config"
	"tb_fraud_rules/internal/handler"
	"tb_fraud_rules/internal/repository"
	"tb_fraud_rules/internal/router"
	"tb_fraud_rules/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	// ---- connection pool ----
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		log.Fatalf("invalid database settings: %v", err)
	}
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = cfg.DBMinConns
	poolCfg.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolCfg.ConnConfig.ConnectTimeout = cfg.DBConnectTimeout

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBConnectTimeout)
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		cancel()
		log.Fatalf("cannot create database pool: %v", err)
	}
	defer pool.Close()

	// ---- fail fast if the DB is unreachable (the password is never printed) ----
	if err := pool.Ping(ctx); err != nil {
		cancel()
		log.Fatalf("cannot connect to PostgreSQL at %s:%s (db=%s, user=%s): %v",
			cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBUser, err)
	}
	cancel()
	log.Printf("connected to PostgreSQL at %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)

	// wiring: repository -> service -> handler
	repo := repository.NewRuleRepository(pool)
	svc := service.NewRuleService(repo)
	h := handler.NewRuleHandler(svc)

	//Route calling
	r := router.New(h)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// graceful shutdown on Ctrl+C or docker stop
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
