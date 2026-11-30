package media

import (
	"net/http"

	"github.com/Nebuska/nebflix/internal/temp"
	"github.com/gin-gonic/gin"
)

func NewHandler() Handler {
	return &handler{}
}

type Handler interface {
	InitRoutes(router *gin.RouterGroup)
}

type handler struct {
}

func (h *handler) InitRoutes(g *gin.RouterGroup) {
	g.GET("/movies", h.GetMovies)
	g.GET("/series", h.GetSeries)
}

func (h *handler) GetMovies(context *gin.Context) {
	context.Data(http.StatusOK, "application/json; charset=utf-8", []byte(temp.GetMovies()))
}

func (h *handler) GetSeries(context *gin.Context) {
	context.Data(http.StatusOK, "application/json; charset=utf-8", []byte(temp.GetTvSeries()))
}
