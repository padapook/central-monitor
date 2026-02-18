package main

import (
    "github.com/padapook/central-monitor/internal/database"
    "github.com/padapook/central-monitor/internal/routes"
    "github.com/gin-gonic/gin"
)

func main() {
    database.InitDB()

    r := gin.Default()
    routes.SetupRoutes(r)

    r.Run(":3000")
}