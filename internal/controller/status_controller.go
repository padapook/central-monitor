package controller

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

type StatusController struct{}

func NewStatusController() *StatusController {
    return &StatusController{}
}

func (ctrl *StatusController) CheckSelf(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

func (ctrl *StatusController) GetAllServices(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"data": "list of services"})
}