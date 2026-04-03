package handlers

import (
    "database/sql"
    "net/http"
    "os"
    "time"
    "lastop/database"
    "lastop/models"
    
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "github.com/google/uuid"
)

func Register(c *gin.Context) {
    var req models.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Проверка существования пользователя
    var exists bool
    database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
    
    if exists {
        c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
        return
    }
    
    // Хеширование пароля
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }
    
    // Создание пользователя
    userID := uuid.New()
    _, err = database.DB.Exec(`
        INSERT INTO users (id, full_name, company_name, email, password_hash) 
        VALUES ($1, $2, $3, $4, $5)`,
        userID, req.FullName, req.CompanyName, req.Email, string(hashedPassword))
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user_id": userID,
    })
}

func Login(c *gin.Context) {
    var req models.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Получение пользователя
    var user models.User
    var passwordHash string
    
    err := database.DB.QueryRow(`
        SELECT id, full_name, company_name, email, password_hash 
        FROM users WHERE email = $1 AND deleted_at IS NULL`,
        req.Email).Scan(&user.ID, &user.FullName, &user.CompanyName, &user.Email, &passwordHash)
    
    if err == sql.ErrNoRows {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
        return
    }
    
    // Проверка пароля
    if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    
    // Генерация JWT токена
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID.String(),
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
        "iat":     time.Now().Unix(),
    })
    
    tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }
    
    // Сохранение сессии
    sessionID := uuid.New()
    expiresAt := time.Now().Add(24 * time.Hour)
    database.DB.Exec(`
        INSERT INTO sessions (id, user_id, token, ip_address, user_agent, expires_at) 
        VALUES ($1, $2, $3, $4, $5, $6)`,
        sessionID, user.ID, tokenString, c.ClientIP(), c.GetHeader("User-Agent"), expiresAt)
    
    // Обновление времени последнего входа
    database.DB.Exec("UPDATE users SET last_login_at = $1 WHERE id = $2", time.Now(), user.ID)
    
    c.JSON(http.StatusOK, gin.H{
        "token": tokenString,
        "user": gin.H{
            "id":           user.ID,
            "full_name":    user.FullName,
            "company_name": user.CompanyName,
            "email":        user.Email,
        },
        "expires_in": 86400,
    })
}

func Logout(c *gin.Context) {
    token := c.GetHeader("Authorization")
    if token == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "No token provided"})
        return
    }
    
    database.DB.Exec("UPDATE sessions SET revoked_at = $1 WHERE token = $2", time.Now(), token)
    c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func GetProfile(c *gin.Context) {
    userID, _ := c.Get("user_id")
    
    var user models.User
    err := database.DB.QueryRow(`
        SELECT id, full_name, company_name, email, is_verified, created_at 
        FROM users WHERE id = $1 AND deleted_at IS NULL`,
        userID).Scan(&user.ID, &user.FullName, &user.CompanyName, &user.Email, &user.IsVerified, &user.CreatedAt)
    
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"user": user})
}

func GetDashboard(c *gin.Context) {
    userID, _ := c.Get("user_id")
    
    c.JSON(http.StatusOK, gin.H{
        "dashboard": gin.H{
            "welcome": "Добро пожаловать в LASTOP!",
            "user_id": userID,
        },
    })
}

func ForgotPassword(c *gin.Context) {
    var req struct {
        Email string `json:"email" binding:"required,email"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Здесь должна быть логика отправки email
    c.JSON(http.StatusOK, gin.H{"message": "If email exists, reset link has been sent"})
}

func ResetPassword(c *gin.Context) {
    var req struct {
        Token    string `json:"token" binding:"required"`
        Password string `json:"password" binding:"required,min=6"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}