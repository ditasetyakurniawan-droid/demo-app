package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/service"
)

// AuthHandler handles authentication
type AuthHandler struct{ S service.AuthService }

func NewAuthHandler(s service.AuthService) AuthHandler { return AuthHandler{S:s} }

func (h AuthHandler) RegisterRoutes(r *gin.RouterGroup) {
    api := r.Group("auth")
    api.POST("/register", h.Register)
    api.POST("/login", h.Login)
}

func (h AuthHandler) Register(c *gin.Context) {
    var req struct{ Username, Password, Role string }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    if err := h.S.Register(c.Request.Context(), &req.Username, &req.Password, &req.Role); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"success":false,"error":{"code":"internal_error","message":err.Error()}})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"success":true,"data":gin.H{"username":req.Username}})
}

func (h AuthHandler) Login(c *gin.Context) {
    var req struct{ Username, Password string }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    token, err := h.S.Login(c.Request.Context(), &req.Username, &req.Password)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"success":false,"error":{"code":"unauthorized","message":err.Error()}})
        return
    }
    c.JSON(http.StatusOK, gin.H{"success":true,"data":gin.H{"token":token}})
}
