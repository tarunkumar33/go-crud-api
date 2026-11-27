package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tarunkumar33/go-crud-api.git/config"
)

func main() {
	config.ConnectDB()
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	router.Run(":3000")
}