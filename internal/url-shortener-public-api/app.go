package publicapi

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"reflect"
	"syscall"
	"time"

	"github.com/gin-contrib/graceful"
	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/shared/constants"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
	"github.com/nicholassiew1991/url-shortener/pkg/module"
)

type Application struct {
	router              *graceful.Graceful
	Configuration       configuration.Configuration
	DbConnectionManager sql.DbConnectionManager
	Logger              *slog.Logger
	modules             []module.Module
}

func Initialize(envFilePath string) *Application {

	var app *Application

	logger := configureLogger()
	configurations := configureAppConfiguration(envFilePath)
	dbConnectionManager := configureDbConnectionManager(configurations)

	router, _ := graceful.Default(
		graceful.WithShutdownTimeout(30*time.Second),
		graceful.WithAfterShutdown(func(ctx context.Context) error {
			logger.Info("Start Disposing Modules...")
			for _, module := range app.modules {
				if err := module.Dispose(ctx); err != nil {
					logger.Error("Failed to dispose module", "type", reflect.TypeOf(module), "error", err)
				}
			}
			return nil
		}),
	)

	app = &Application{
		router:              router,
		Configuration:       configurations,
		DbConnectionManager: dbConnectionManager,
		Logger:              logger,
	}

	app.configureModules()

	return app
}

func (app *Application) Start() (err error) {

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := app.router.RunWithContext(context.Background()); err != nil && err != context.Canceled {
			panic(err)
		}
	}()

	<-ctx.Done()
	app.Logger.Info("Shutdown signal received, starting graceful shutdown...")

	if err := app.router.Shutdown(context.Background()); err != nil {
		app.Logger.Error("Error during shutdown", "error", err)
	}

	return nil
}

func (app *Application) configureModules() {

	app.modules = append(
		app.modules,
		link.NewLinkModule(),
	)

	for _, module := range app.modules {
		module.Configure(app.router, app.Configuration, app.DbConnectionManager, app.Logger)
	}

}

func configureAppConfiguration(envFilePath string) (configurations configuration.Configuration) {

	var err error

	if configurations, err = configuration.NewViperConfiguration(envFilePath); err != nil {
		panic(err)
	}

	return
}

func configureDbConnectionManager(configurations configuration.Configuration) (manager sql.DbConnectionManager) {

	manager = sql.NewDbConnectionManager()

	urlShortenerDbParam := &sql.PostgresDbConnectionParam{Base: sql.BaseDbConnectionParam{
		Host:     configurations.GetString("DATASOURCES_URL_SHORTENER_HOST"),
		Port:     configurations.GetInt("DATASOURCES_URL_SHORTENER_PORT"),
		User:     configurations.GetString("DATASOURCES_URL_SHORTENER_USERNAME"),
		Password: configurations.GetString("DATASOURCES_URL_SHORTENER_PASSWORD"),
		Database: configurations.GetString("DATASOURCES_URL_SHORTENER_NAME"),
	}}

	if _, err := manager.Connect(constants.DbConnectionNameUrlShortener, urlShortenerDbParam); err != nil {
		panic(err)
	}

	return manager
}

func configureLogger() *slog.Logger {

	handlerOpt := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}

	var handler slog.Handler

	if gin.Mode() != gin.ReleaseMode {
		handlerOpt.Level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, handlerOpt)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpt)
	}

	return slog.New(handler)
}
