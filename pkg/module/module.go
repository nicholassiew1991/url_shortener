package module

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/pkg/configuration"
	"github.com/nicholassiew1991/url-shortener/pkg/database/sql"
)

type Module interface {
	Configure(router gin.IRouter, config configuration.Configuration, dbConnectionManager sql.DbConnectionManager, logger *slog.Logger)

	Dispose(ctx context.Context) error
}
