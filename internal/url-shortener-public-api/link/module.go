package link

import (
	gosql "database/sql"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/shared/constants"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/handlers"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/repositories"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
)

func ConfigureModule(router gin.IRouter, configurations configuration.Configuration, dbConnectionManager sql.DbConnectionManager) {

	var db *gosql.DB
	var err error

	if db, err = dbConnectionManager.Get(constants.DbConnectionNameUrlShortener); err != nil {
		panic(err)
	}

	linkRepository := repositories.NewLinkRepository(db)
	linkService := services.NewLinkSerice(linkRepository)

	router.GET("/:code", handlers.Redirect(linkService))
	router.POST("/api/v1/links", handlers.CreateLinkHandler(linkService))
}
