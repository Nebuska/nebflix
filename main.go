package main

import (
	"time"

	"github.com/Nebuska/nebflix/api/v1/media"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func corsMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

func main() {
	router := gin.Default()
	router.Use(corsMiddleware())

	mediaHandler := media.NewHandler()

	mediaHandler.InitRoutes(router.Group("/media"))

	err := router.Run(":8080")
	if err != nil {
		return
	}

}
