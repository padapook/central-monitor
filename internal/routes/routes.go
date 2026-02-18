package routes

import "github.com/gin-gonic/gin"

func SetupRoutes(r *gin.Engine) {
    v1 := r.Group("/api/v1")
    {
        MonitorRoutes(v1) 
        LogRoutes(v1)
    }
}