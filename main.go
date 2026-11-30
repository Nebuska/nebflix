package main

import (
	"github.com/Nebuska/nebflix/api/v1/media"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	mediaHandler := media.NewHandler()

	mediaHandler.InitRoutes(router.Group("/media"))

	err := router.Run(":8080")
	if err != nil {
		return
	}

}
