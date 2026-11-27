package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/tarunkumar33/go-crud-api.git/config"
	"github.com/tarunkumar33/go-crud-api.git/routes"
)

func main() {
	config.ConnectDB()
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
		// Swagger route
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.UserRoutes(router)
	router.Run(":3000")
}