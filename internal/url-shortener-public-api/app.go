package publicapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/shared/constants"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
)

type Application struct {
	engine              *gin.Engine
	Configuration       configuration.Configuration
	DbConnectionManager sql.DbConnectionManager
	Logger              *slog.Logger
}

func Initialize(envFilePath string) *Application {

	logger := configureLogger()
	configurations := configureAppConfiguration(envFilePath)
	dbConnectionManager := configureDbConnectionManager(configurations)

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	app := &Application{
		engine:              engine,
		Configuration:       configurations,
		DbConnectionManager: dbConnectionManager,
		Logger:              logger,
	}

	app.configureModules()

	return app
}

func (app *Application) Start() (err error) {

	srv := &http.Server{
		Addr:    ":8080",
		Handler: app.engine,
	}

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Error("Failed to start Url Shortener API server.", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("Received termination signal. Stop receiving new requests.")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		app.Logger.Error("Failed to shutdown gracefully. Terminating application.", "error", err)
	}

	return nil
}

func (app *Application) configureModules() {
	link.ConfigureModule(app.engine, app.Configuration, app.DbConnectionManager)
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
