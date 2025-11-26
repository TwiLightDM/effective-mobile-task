package main

import (
	"context"
	"effective-mobile-task/configs"
	"effective-mobile-task/internal/app"
	_ "effective-mobile-task/internal/docs"
	"errors"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// @title           Effective Mobile Task
// @version         1.0
// @description     API for working with users and subscriptions

// @host      localhost:8080
// @BasePath  /

func main() {
	cfg, err := configs.New()
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		address := cfg.Http.Host + ":" + cfg.Http.Port
		application.Logger.Info("starting server", zap.String("address", address))

		if err = application.Echo.Start(address); err != nil && !errors.Is(http.ErrServerClosed, err) {
			application.Logger.Fatal("failed to start server", zap.Error(err))
		}
	}()

	<-quit
	application.Logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = application.Echo.Shutdown(ctx); err != nil {
		application.Logger.Error("failed to gracefully shutdown server", zap.Error(err))
	} else {
		application.Logger.Info("server stopped gracefully")
	}

	defer application.Close()
}
