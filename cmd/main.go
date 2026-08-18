package main

import (
    "net/http"
    "time"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/handler"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/service"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/repo"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
    "gorm.io/gorm"
    "gorm.io/driver/mysql"
)

func main() {
    dsn := os.Getenv("DB_DSN")
    if dsn == "" {
        dsn = "user:password@tcp(" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + ")/" + os.Getenv("DB_NAME") + "?charset=utf8mb4&parseTime=True&loc=Local"
    }
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("failed to connect database")
    }

    // Auto migrate
    db.AutoMigrate(&models.Order{}, &models.OrderItem{}, &models.KitchenQueueEntry{}, &models.Payment{}, &models.InventoryItem{}, &models.StockMovement{})

    orderRepo := repo.NewOrderRepo(db)
    orderSvc := service.NewOrderService(orderRepo)

    r := gin.New()
    r.Use(gin.Logger())
    r.Use(gin.Recovery())

    api := r.Group("/api/v1")
    h := handler.NewOrderHandler(orderSvc)
    h.RegisterRoutes(api)

    srv := &http.Server{Addr: ":8080", Handler: r, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
    _ = srv.ListenAndServe()
}
