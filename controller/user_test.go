package controller_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tarunkumar33/go-crud-api.git/controller"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/users", controller.CreateUser)
	r.GET("/users", controller.GetUsers)
	r.GET("/users/:id", controller.GetUserByID)
	r.PUT("/users/:id", controller.UpdateUser)
	r.DELETE("/users/:id", controller.DeleteUser)
	return r
}

func TestGetUsers(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/users", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// assert.Equal(t, http.StatusOK, w.Code)
}