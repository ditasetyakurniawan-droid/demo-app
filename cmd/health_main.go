package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/health"
)

func main() {
    r := gin.New()
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, health.GetHealth())
    })
    r.Run(":8080")
}
