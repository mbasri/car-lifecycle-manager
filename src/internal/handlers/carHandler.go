package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"

	"github.com/mbasri/car-lifecycle-manager/internal/models/data"
)


func GetCarHandler(c *gin.Context){
	c.IndentedJSON(http.StatusOK, data.Car{})
}

func NewCarHandler(c *gin.Context){
	c.IndentedJSON(http.StatusOK, data.Car{})
}