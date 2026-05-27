package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services"
)

func Redirect(linkService services.LinkService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if url, err := linkService.GetOriginalUrl(c.Param("code")); err != nil {
			c.Status(http.StatusNotFound)
		} else {
			c.Redirect(http.StatusFound, url)
		}
	}
}
