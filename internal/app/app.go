package app

import (
	"effective-mobile-task/configs"
	_ "effective-mobile-task/internal/docs"
	"effective-mobile-task/internal/handlers"
	"effective-mobile-task/internal/services/subscriptionService"
	"effective-mobile-task/internal/services/userService"
	"effective-mobile-task/package/database"
	"effective-mobile-task/package/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	Echo   *echo.Echo
	Logger *zap.Logger
	DB     *gorm.DB
}

func NewApp(cfg *configs.Config) (*App, error) {
	log, err := logger.NewLogger(cfg.Logger.Level)
	if err != nil {
		return nil, err
	}

	db, err := database.InitDB(cfg.Database.HostDatabase, cfg.Database.PortDatabase, cfg.Database.User, cfg.Database.Password, cfg.Database.DbName)
	if err != nil {
		return nil, err
	}

	userRepo := userService.NewUserRepository(db, log)
	subRepo := subscriptionService.NewSubscriptionRepository(db, log)

	userSvc := userService.NewUserService(userRepo, log)
	subSvc := subscriptionService.NewSubscriptionService(subRepo, log)

	userHandler := handlers.NewUserHandler(userSvc, log)
	subHandler := handlers.NewSubscriptionHandler(subSvc, log)

	e := echo.New()
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	registerRoutes(e, userHandler, subHandler)

	return &App{Echo: e, Logger: log, DB: db}, nil
}

func (a *App) Close() {
	sqlDB, err := a.DB.DB()
	if err != nil {
		a.Logger.Error("failed to get sql.DB from gorm", zap.Error(err))
		return
	}

	if err = sqlDB.Close(); err != nil {
		a.Logger.Error("failed to close database", zap.Error(err))
	} else {
		a.Logger.Info("database connection closed")
	}
}

func registerRoutes(e *echo.Echo, userHandler *handlers.UserHandler, subHandler *handlers.SubscriptionHandler) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	users := e.Group("/users")
	users.POST("", userHandler.Post)
	users.GET("", userHandler.List)
	users.GET("/:id", userHandler.Get)
	users.PATCH("/:id", userHandler.Patch)
	users.DELETE("/:id", userHandler.Delete)

	subs := e.Group("/subscriptions")
	subs.POST("", subHandler.Post)
	subs.GET("", subHandler.List)
	subs.GET("/:id", subHandler.Get)
	subs.PATCH("/:id", subHandler.Patch)
	subs.DELETE("/:id", subHandler.Delete)
	subs.GET("/:user_id/:service_name/total", subHandler.CalculateTotalPriceByUserIdAndServiceName)
}
