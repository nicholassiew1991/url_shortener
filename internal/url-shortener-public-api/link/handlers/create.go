package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api/link/services"
)

type createLinkRequest struct {
	Url string `json:"url" binding:"required,http_url"`
}

type createLinkResponse struct {
	Id              int64     `json:"id"`
	Code            string    `json:"code"`
	Url             string    `json:"url"`
	CreatedDateTime time.Time `json:"created_datetime"`
}

func CreateLinkHandler(linkService services.LinkService) gin.HandlerFunc {
	return func(c *gin.Context) {

		var request createLinkRequest

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		link, err := linkService.Create(request.Url)

		if err != nil {
			slog.Error(fmt.Sprintf("Error while creating new link. Message: %s\n", err.Error()))
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal Server Error"})
			return
		}

		response := &createLinkResponse{
			Id:              link.Id,
			Code:            link.Code,
			Url:             link.Url,
			CreatedDateTime: link.CreatedDateTime,
		}

		c.JSON(http.StatusCreated, response)
	}
}
