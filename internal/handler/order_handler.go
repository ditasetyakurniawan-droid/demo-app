package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/service"
)

// OrderHandler handles HTTP for order routes
type OrderHandler struct{ S service.OrderService }

func NewOrderHandler(s service.OrderService) OrderHandler { return OrderHandler{S:s} }

func (h OrderHandler) RegisterRoutes(r *gin.RouterGroup) {
    g := r.Group("orders")
    g.POST("", h.Create)
    g.GET("/:id", h.Get)
    g.PATCH("/:id/status", h.UpdateStatus)
    // list/filter omitted
}

func (h OrderHandler) Create(c *gin.Context) {
    var req models.Order
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    // Set default status
    req.Status = models.OrderPending
    if err := h.S.Create(c.Request.Context(), &req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"success":false,"error":{"code":"internal_error","message":err.Error()}})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"success":true,"data":req})
}

func (h OrderHandler) Get(c *gin.Context) {
    id := c.Param("id")
    o, err := h.S.R.FindByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"success":false,"error":{"code":"not_found","message":"order not found"}})
        return
    }
    c.JSON(http.StatusOK, gin.H{"success":true,"data":o})
}

func (h OrderHandler) UpdateStatus(c *gin.Context) {
    id := c.Param("id")
    var body struct{ Status string `json:"status"` }
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    status := models.OrderStatus(body.Status)
    o, err := h.S.UpdateStatus(c.Request.Context(), id, status)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"success":false,"error":{"code":"internal_error","message":err.Error()}})
        return
    }
    c.JSON(http.StatusOK, gin.H{"success":true,"data":o})
}

// Other handlers (Kitchen, Payment, Inventory, Report) would be similar but omitted for brevity
