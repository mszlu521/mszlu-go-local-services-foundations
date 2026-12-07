package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	target := flag.String("check", "", "check an HTTP health endpoint and exit")
	flag.Parse()
	if *target != "" {
		if err := check(*target); err != nil {
			slog.Error("check failed", "reason", err.Error())
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("service stopped", "reason", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	handler, err := newApplication(cfg)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", cfg.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	workingDir, err := os.Getwd()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	slog.Info("listening", "addr", listener.Addr().String(), "pid", os.Getpid(),
		"working_dir", workingDir, "data_dir", cfg.DataDir, "name", cfg.Name)
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	select {
	case err := <-finished:
		return err
	case <-ctx.Done():
	}
	stop, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()
	if err := server.Shutdown(stop); err != nil {
		_ = server.Close()
		return err
	}
	if err := <-finished; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	slog.Info("shutdown complete")
	return nil
}
