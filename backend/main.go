package main

import (
    "log"
    "os"
    "lastop/database"
    "lastop/handlers"
    "lastop/middleware"
    
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Загрузка переменных окружения
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }
    
    // Подключение к БД
    database.InitDB()
    defer database.CloseDB()
    
    // Инициализация роутера
    r := gin.Default()
    
    // CORS настройки
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))
    
    // Публичные маршруты
    auth := r.Group("/api/auth")
    {
        auth.POST("/register", handlers.Register)
        auth.POST("/login", handlers.Login)
        auth.POST("/logout", handlers.Logout)
        auth.POST("/forgot-password", handlers.ForgotPassword)
        auth.POST("/reset-password", handlers.ResetPassword)
    }
    
    // Защищенные маршруты
    protected := r.Group("/api")
    protected.Use(middleware.AuthMiddleware())
    {
        protected.GET("/profile", handlers.GetProfile)
        protected.GET("/dashboard", handlers.GetDashboard)
    }
    
    // Запуск сервера
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    log.Printf("Server starting on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}