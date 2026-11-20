package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"bugtracker/notifications/internal/infrastructure/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Application struct {
	Public, Private http.Handler
	Work            func(context.Context)
}
type Build func(context.Context, *pgxpool.Pool, config.Config, *slog.Logger) (Application, error)

func Main(name string, build Build) {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", name)
	if err := run(name, build, log); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(name string, build Build, log *slog.Logger) error {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	path := flags.String("config", "../../infra/configs/"+name+".local.yaml", "YAML configuration file")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	cfg, err := config.Load(*path)
	if err != nil {
		return err
	}
	if cfg.Service != name {
		return fmt.Errorf("configuration is for another service")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pc, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("invalid database configuration")
	}
	pc.MaxConns = cfg.PoolMax
	pc.MinConns = 1
	pc.ConnConfig.ConnectTimeout = 5 * time.Second
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return err
	}
	defer pool.Close()
	check, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.Ping(check)
	cancel()
	if err != nil {
		return err
	}
	app, err := build(ctx, pool, cfg, log)
	if err != nil {
		return err
	}
	var workers sync.WaitGroup
	if app.Work != nil {
		workers.Add(1)
		go func() { defer workers.Done(); app.Work(ctx) }()
	}
	servers := []*http.Server{}
	errorsCh := make(chan error, 2)
	for _, endpoint := range []struct {
		address string
		handler http.Handler
	}{{cfg.Address, app.Public}, {cfg.InternalAddress, app.Private}} {
		srv := &http.Server{
			Addr:              endpoint.address,
			Handler:           endpoint.handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       60 * time.Second,
			WriteTimeout:      60 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    64 * 1024,
		}
		servers = append(servers, srv)
		go func() { log.Info("http server started", "address", srv.Addr); errorsCh <- srv.ListenAndServe() }()
	}
	select {
	case <-ctx.Done():
	case err = <-errorsCh:
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, srv := range servers {
		if e := srv.Shutdown(shutdown); e != nil {
			_ = srv.Close()
		}
	}
	workers.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
