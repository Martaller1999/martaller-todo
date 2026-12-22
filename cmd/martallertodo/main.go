package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/Martaller1999/martaller-todo/internal/core/config"
	core_logger "github.com/Martaller1999/martaller-todo/internal/core/logger"
	core_pgx_pool "github.com/Martaller1999/martaller-todo/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/Martaller1999/martaller-todo/internal/core/transport/http/middleware"
	core_http_server "github.com/Martaller1999/martaller-todo/internal/core/transport/http/server"
	stats_postgres_repository "github.com/Martaller1999/martaller-todo/internal/features/stats/repository/postgres"
	stats_service "github.com/Martaller1999/martaller-todo/internal/features/stats/service"
	stats_transport_http "github.com/Martaller1999/martaller-todo/internal/features/stats/transport/http"
	tasks_postgres_repository "github.com/Martaller1999/martaller-todo/internal/features/tasks/repository/postgres"
	tasks_service "github.com/Martaller1999/martaller-todo/internal/features/tasks/service"
	tasks_transport_http "github.com/Martaller1999/martaller-todo/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/Martaller1999/martaller-todo/internal/features/users/repository/postgres"
	users_service "github.com/Martaller1999/martaller-todo/internal/features/users/service"
	users_transport_http "github.com/Martaller1999/martaller-todo/internal/features/users/transport/http"
	web_fs_repository "github.com/Martaller1999/martaller-todo/internal/features/web/repository/file_system"
	web_service "github.com/Martaller1999/martaller-todo/internal/features/web/service"
	web_transport_http "github.com/Martaller1999/martaller-todo/internal/features/web/transport/http"
	"go.uber.org/zap"

	_ "github.com/Martaller1999/martaller-todo/docs"
)

// make env-cleanup
// make env-up
// make migrate-up
// make env-port-forward
// @title        Martaller Todo API
// @version      1.0
// @description  Martallertodo REST-API scheme
// @host         127.0.0.1:5050
// @BasePath     /api/v1
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("ошибка инициализации логера:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("Часовой пояс приложения", zap.Any("zone", time.Local))

	logger.Debug("initializing postgres connection pool")
	pool, err := core_pgx_pool.NewPool(
		ctx,
		core_pgx_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTasksRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksService)

	logger.Debug("initializing feature", zap.String("feature", "stats"))
	statsRepository := stats_postgres_repository.NewStatsRepository(pool)
	statsService := stats_service.NewStatsService(statsRepository)
	statsTransportHTTP := stats_transport_http.NewStatsHTTPHandler(statsService)

	logger.Debug("initializing feature", zap.String("feature", "web"))
	webRepository := web_fs_repository.NewWebRepository()
	webService := web_service.NewWebService(webRepository)
	webTransportHttp := web_transport_http.NewHTTPHandler(webService)

	logger.Debug("initializing HTTP server")
	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	apiVersionRouterV1 := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouterV1.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(tasksTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(statsTransportHTTP.Routes()...)

	/* apiVersionRouterV2 := core_http_server.NewAPIVersionRouter(
		core_http_server.ApiVersion2,
		core_http_middleware.Dummy("api v2 middleware"),
		)
	apiVersionRouterV2.RegisterRoutes(usersTransportHTTP.Routes()...)*/

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
		//apiVersionRouterV2,
	)
	httpServer.RegisterRoutes(webTransportHttp.Routes()...)
	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
