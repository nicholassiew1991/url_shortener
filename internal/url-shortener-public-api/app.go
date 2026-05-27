package publicapi

import (
	"log/slog"
	"os"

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
	return app.engine.Run()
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
