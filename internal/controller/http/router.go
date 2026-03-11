package http

import (
	"net/http"

	v1 "github.com/Megidy/feed/internal/controller/http/v1"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Router struct {
	echo              *echo.Echo
	messageController *v1.MessageController
}

func NewRouter(echo *echo.Echo, messageController *v1.MessageController) *Router {
	return &Router{
		echo:              echo,
		messageController: messageController,
	}
}

func (r *Router) RegisterRoutes() {
	r.echo.Use(middleware.CORS())
	r.echo.Use(middleware.RequestLogger())

	r.echo.GET("/health", func(c echo.Context) error { return c.JSON(http.StatusOK, map[string]string{"status": "healthy"}) })
	v1 := r.echo.Group("/v1")

	v1.POST("/messages", r.messageController.Create)
	v1.GET("/messages", r.messageController.GetAllWithPagination)
	v1.GET("/messages/sse", r.messageController.GetMessageEvent)
}
