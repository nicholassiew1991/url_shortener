package publicapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/shared/constants"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
	"github.com/nicholassiew1991/url-shortener/pkg/module"
)

type Application struct {
	engine              *gin.Engine
	Configuration       configuration.Configuration
	DbConnectionManager sql.DbConnectionManager
	Logger              *slog.Logger
	modules             []module.Module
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
		app.Logger.Info("Staring Url Shortner API Server...")
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			app.Logger.Error("Failed to start Url Shortener API server.", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("Received termination signal.")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	shutdownWg := &sync.WaitGroup{}

	shutdownWg.Go(func() {
		app.Logger.Info("Shutting down server. Stop receiving new requests.")
		if err := srv.Shutdown(ctx); err != nil {
			app.Logger.Error("Failed to shutdown gracefully. Terminating application.", "error", err)
		}
	})

	for _, module := range app.modules {
		shutdownWg.Go(func() {
			app.Logger.Info("Start disposing module.", "type", reflect.TypeOf(module))
			if err := module.Dispose(ctx); err != nil {
				app.Logger.Error("Failed to dispose module", "type", reflect.TypeOf(module), "error", err)
			}
		})
	}

	shutdownWgDone := make(chan struct{})
	go func() {
		app.Logger.Info("Waiting Shutdown WorkGroup")
		shutdownWg.Wait()
		app.Logger.Info("Shutdown WorkGroup Finished")
		close(shutdownWgDone)
	}()

	select {
	case <-shutdownWgDone:
		app.Logger.Info("Server shutdown successfully")
	case <-ctx.Done():
		app.Logger.Info("Shutdown server timeout.", "error", ctx.Err())
	}

	return nil
}

func (app *Application) configureModules() {

	app.modules = append(
		app.modules,
		link.NewLinkModule(),
	)

	for _, module := range app.modules {
		module.Configure(app.engine, app.Configuration, app.DbConnectionManager, app.Logger)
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
