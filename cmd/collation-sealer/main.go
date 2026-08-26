package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"collation-sealer/internal/httpapi"
	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("服务退出", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}
	if cfg.selfCheck {
		return runSelfCheck(cfg.addr)
	}
	repository, err := store.Open(cfg.dataDir)
	if err != nil {
		return err
	}
	application := service.New(repository)
	handler := httpapi.NewHandler(application)
	server := httpapi.NewServer(cfg.addr, handler.Routes())
	listener, err := httpapi.Listen(server)
	if err != nil {
		return fmt.Errorf("监听 %s: %w", cfg.addr, err)
	}
	serveErrors := make(chan error, 1)
	go func() { serveErrors <- server.Serve(listener) }()
	slog.Info("古籍校勘定稿封存服务已启动", "addr", cfg.addr, "data_dir", cfg.dataDir)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)
	select {
	case signal := <-signals:
		slog.Info("收到终止信号", "signal", signal.String())
		if err := httpapi.Shutdown(server); err != nil {
			return fmt.Errorf("关闭 HTTP 服务: %w", err)
		}
		serveErr := <-serveErrors
		if !errors.Is(serveErr, http.ErrServerClosed) {
			return serveErr
		}
		return nil
	case serveErr := <-serveErrors:
		if errors.Is(serveErr, http.ErrServerClosed) {
			return nil
		}
		return serveErr
	}
}
