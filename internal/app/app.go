package app

import (
	"effective-mobile-task/configs"
	_ "effective-mobile-task/internal/docs"
	"effective-mobile-task/internal/handlers"
	"effective-mobile-task/internal/services/subscriptionService"
	"effective-mobile-task/internal/services/userService"
	"effective-mobile-task/package/database"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"
)

type App struct {
	Echo   *echo.Echo
	Logger *zap.Logger
}

func NewApp(cfg *configs.Config) (*App, error) {
	logger, _ := zap.NewProduction()

	db, err := database.InitDB(cfg.Database.HostDatabase, cfg.Database.PortDatabase, cfg.Database.User, cfg.Database.Password, cfg.Database.DbName)
	if err != nil {
		return nil, err
	}

	userRepo := userService.NewUserRepository(db, logger)
	subRepo := subscriptionService.NewSubscriptionRepository(db, logger)

	userSvc := userService.NewUserService(userRepo, logger)
	subSvc := subscriptionService.NewSubscriptionService(subRepo, logger)

	userHandler := handlers.NewUserHandler(userSvc, logger)
	subHandler := handlers.NewSubscriptionHandler(subSvc, logger)

	e := echo.New()
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	registerRoutes(e, userHandler, subHandler)

	return &App{Echo: e, Logger: logger}, nil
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
