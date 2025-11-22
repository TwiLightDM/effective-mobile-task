package main

import (
	"effective-mobile-task/configs"
	"effective-mobile-task/internal/app"
	_ "effective-mobile-task/internal/docs"
	"go.uber.org/zap"
	"log"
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
	defer application.Logger.Sync()

	if err = application.Echo.Start(cfg.Http.Host + ":" + cfg.Http.Port); err != nil {
		application.Logger.Fatal("fail to start server", zap.Error(err))
	}
}
