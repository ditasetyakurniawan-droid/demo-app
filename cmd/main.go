package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/mattn/go-colorable"
    "golang.org/x/crypto/bcrypt"
)

// --- models ---

type User struct {
    ID       uuid.UUID `json:"id"`
    Username string    `json:"username"`
    Password string    `json:"-"`
    Role     string    `json:"role"`
}

// --- in‑memory user store for prototype ---
var users = map[string]User{}

// --- helpers ---
func hashPassword(p string) (string, error) {
    b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
    return string(b), err
}

func verifyPassword(hash, p string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

// --- JWT placeholder ---
func generateJWT(u User) string {
    // for demo purposes; replace with real JWT logic
    return "header.payload.signature"
}

func authMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // placeholder: allow all
        c.Set("user", User{ID: uuid.Nil, Role: "SUPER_ADMIN"})
        c.Next()
    }
}

// --- handlers ---
func registerHandler(c *gin.Context) {
    var req struct{ Username, Password, Role string }
    if err := c.BindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    if _, exists := users[req.Username]; exists {
        c.JSON(http.StatusConflict, gin.H{"success":false,"error":{"code":"user_exists","message":"username already taken"}})
        return
    }
    h, _ := hashPassword(req.Password)
    u := User{ID: uuid.New(), Username: req.Username, Password: h, Role: req.Role}
    users[req.Username] = u
    c.JSON(http.StatusCreated, gin.H{"success":true,"data":gin.H{"id":u.ID.String()} })
}

func loginHandler(c *gin.Context) {
    var req struct{ Username, Password string }
    if err := c.BindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"success":false,"error":{"code":"invalid_request","message":err.Error()}})
        return
    }
    u, ok := users[req.Username]
    if !ok || !verifyPassword(u.Password, req.Password) {
        c.JSON(http.StatusUnauthorized, gin.H{"success":false,"error":{"code":"unauthorized","message":"invalid credentials"}})
        return
    }
    token := generateJWT(u)
    c.JSON(http.StatusOK, gin.H{"success":true,"data":gin.H{"token":token}})
}

func meHandler(c *gin.Context) {
    u, _ := c.Get("user")
    c.JSON(http.StatusOK, gin.H{"success":true,"data":u})
}

func healthHandler(c *gin.Context) { c.JSON(200, gin.H{"status":"ok"}) }
func readyHandler(c *gin.Context) { c.JSON(200, gin.H{"status":"ready"}) }

func main() {
    // Logging to Windows compatible console if needed
    log.SetOutput(colorable.NewColorableStdout())

    r := gin.New()
    r.Use(gin.LoggerWithWriter(os.Stdout))
    r.Use(gin.Recovery())
    r.Use(func(c *gin.Context) {
        c.Set("request_id", uuid.New().String())
        c.Next()
    })

    // CORS
    r.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
        if c.Request.Method == http.MethodOptions {
            c.AbortWithStatus(200)
            return
        }
        c.Next()
    })

    // health
    r.GET("/health", healthHandler)
    r.GET("/ready", readyHandler)

    api := r.Group("/api/v1")
    {
        auth := api.Group("/auth")
        {
            auth.POST("/register", registerHandler)
            auth.POST("/login", loginHandler)
            auth.GET("/me", authMiddleware(), meHandler)
        }
        // Future routes: /restaurants, /menu etc.
    }

    srv := &http.Server{Addr: ":8080", Handler: r, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}

    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %s", err)
        }
    }()

    // graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("Shutting down server...")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
    log.Println("Server exiting")
}
