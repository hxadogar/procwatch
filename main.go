package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/hxadogar/procwatch/api"
	"github.com/hxadogar/procwatch/config"
	"github.com/hxadogar/procwatch/supervisor"
)

func main() {
	configPath := flag.String("config", "", "path to procwatch config")
	flag.Parse()

	if *configPath == "" {
		fmt.Fprintln(os.Stderr, "error: --config is required")
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s := supervisor.New(cfg)
	s.Start(ctx)

	server := &http.Server{
		Addr:    cfg.APIAddr,
		Handler: api.NewHandler(s),
	}

	go func() {
		<-ctx.Done()
		s.Stop()
		_ = server.Shutdown(context.Background())
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
