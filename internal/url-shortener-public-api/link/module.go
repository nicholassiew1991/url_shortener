package link

import (
	"context"
	gosql "database/sql"
	"log/slog"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/shared/constants"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/handlers"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
	"github.com/nicholassiew1991/url-shortener/pkg/module"
)

type linkModule struct {
	wgRedirectRecord sync.WaitGroup
}

func NewLinkModule() module.Module {
	return &linkModule{
		wgRedirectRecord: sync.WaitGroup{},
	}
}

func (m *linkModule) Configure(router gin.IRouter, config configuration.Configuration, dbConnectionManager sql.DbConnectionManager, logger *slog.Logger) {

	var db *gosql.DB
	var err error

	if db, err = dbConnectionManager.Get(constants.DbConnectionNameUrlShortener); err != nil {
		panic(err)
	}

	linkRepository := repositories.NewLinkRepository(db)
	redirectRecordRepository := repositories.NewRedirectRecordRepository(db)
	linkService := services.NewLinkSerice(linkRepository, redirectRecordRepository, &m.wgRedirectRecord, logger)

	router.GET("/:code", handlers.Redirect(linkService))
	router.POST("/api/v1/links", handlers.CreateLinkHandler(linkService))

}

func (m *linkModule) Dispose(ctx context.Context) error {
	m.wgRedirectRecord.Wait()
	return nil
}
