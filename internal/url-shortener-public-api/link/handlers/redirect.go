package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services"
)

func Redirect(linkService services.LinkService) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Param("code")
		if url, err := linkService.GetOriginalUrl(code); err != nil {
			c.Status(http.StatusNotFound)
		} else {
			linkService.CreateRedirectRecord(code, c.Request.Header, c.Request.URL.Query())
			c.Redirect(http.StatusFound, url)
		}
	}
}
