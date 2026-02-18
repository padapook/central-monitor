package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/padapook/central-monitor/internal/controller"
)

func MonitorRoutes(rg *gin.RouterGroup) {
    monitor := rg.Group("/monitor")
    statusCtrl := controller.NewStatusController()

    monitor.GET("/health", statusCtrl.CheckSelf)
    monitor.GET("/status", statusCtrl.GetAllServices)
}