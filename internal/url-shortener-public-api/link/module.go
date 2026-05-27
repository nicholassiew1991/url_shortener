package link

import (
	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
)

func ConfigureModule(router gin.IRouter, configurations configuration.Configuration, dbConnectionManager sql.DbConnectionManager) {

}
