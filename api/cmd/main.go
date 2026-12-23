package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"phishing-sentinel/internal"
)

var (
	db         *gorm.DB
	JWT_SECRET []byte
)

type Claims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Authorization header required"})
			return
		}

		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token format"})
			return
		}

		tokenString := bearerToken[1]
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return JWT_SECRET, nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid or expired token"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}

func handleStats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context missing"})
		return
	}

	var totalScanned int64
	var threatsBlocked int64

	db.Model(&internal.ScanLog{}).
		Where("user_id = ?", userID).
		Count(&totalScanned)

	db.Model(&internal.ScanLog{}).
		Where("user_id = ? AND is_spoof = ?", userID, true).
		Count(&threatsBlocked)

	trustScore := 100.0
	if totalScanned > 0 {
		trustScore = 100.0 - (float64(threatsBlocked)/float64(totalScanned))*100.0
	}

	c.JSON(http.StatusOK, gin.H{
		"scanned":        totalScanned,
		"threatsBlocked": threatsBlocked,
		"trustScore":     trustScore,
	})
}

func handleGetProfile(c *gin.Context) {
	userID, _ := c.Get("userID")

	var user internal.User
	if err := db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"email": user.Email,
		"name":  user.Name,
	})
}

func handleUpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	name := strings.TrimSpace(req.Name)
	if len(name) > 80 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name too long (max 80 characters)"})
		return
	}

	if err := db.Model(&internal.User{}).Where("id = ?", userID).Update("name", name).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"name": name})
}

func handleAnalyze(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req AnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mlResponse, err := forwardToMLService(req)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ML Service Unreachable"})
		return
	}

	newLog := internal.ScanLog{
		UserID:          userID.(uint),
		URL:             req.URL,
		IsSpoof:         mlResponse.IsSpoof,
		ConfidenceScore: mlResponse.ConfidenceScore,
		ThreatLevel:     mlResponse.ThreatLevel,
		Timestamp:       time.Now(),
	}

	if result := db.Create(&newLog); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save log"})
		return
	}

	c.JSON(http.StatusOK, mlResponse)
}

func handleLogin(c *gin.Context) {
	var loginReq struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	var user internal.User
	if err := db.Where("email = ?", loginReq.Email).First(&user).Error; err != nil {
		// Generic message so we don't reveal which emails are registered.
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	if !checkPassword(&user, loginReq.Password) {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(JWT_SECRET)

	c.JSON(200, gin.H{"token": tokenString})
}

func handleRegister(c *gin.Context) {
	var regReq struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&regReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var existingUser internal.User
	if err := db.Where("email = ?", regReq.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(regReq.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not process password"})
		return
	}

	newUser := internal.User{
		Email:    regReq.Email,
		Password: string(hashed),
	}

	if err := db.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

// checkPassword verifies a plaintext password against the stored value.
// New accounts store a bcrypt hash. Any legacy rows created before password
// hashing stored plaintext; those are transparently verified once and then
// upgraded to a bcrypt hash in place, so existing users are not locked out.
func checkPassword(user *internal.User, plaintext string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(plaintext)); err == nil {
		return true
	}

	// Legacy plaintext fallback + one-time upgrade.
	if user.Password == plaintext {
		if hashed, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost); err == nil {
			user.Password = string(hashed)
			db.Model(user).Update("password", user.Password)
		}
		return true
	}

	return false
}

// parseOrigins builds an allowlist set from a comma-separated env value.
// When empty, it returns a sensible default for the hosted dashboard and
// local Vite dev server.
func parseOrigins(raw string) map[string]bool {
	defaults := []string{
		"https://phishing-sentinel.netlify.app",
		"http://localhost:5173",
	}

	set := make(map[string]bool)
	if strings.TrimSpace(raw) == "" {
		for _, o := range defaults {
			set[o] = true
		}
		return set
	}

	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimSpace(o); o != "" {
			set[o] = true
		}
	}
	return set
}

func main() {

	// Load .env for LOCAL only. Tries the current dir first (run from ./api),
	// then the repo root as a fallback.
	if err := godotenv.Load(); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			log.Println("No .env file found, using system environment variables")
		}
	}

	// Load environment variables
	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		log.Fatal("DATABASE_URI is not set")
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is not set")
	}

	JWT_SECRET = []byte(secret)

	db = internal.InitDB(dsn)

	// Optional admin seed — only when SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD are
	// both provided. No default credentials are baked into the binary.
	if adminEmail := os.Getenv("SEED_ADMIN_EMAIL"); adminEmail != "" {
		if adminPass := os.Getenv("SEED_ADMIN_PASSWORD"); adminPass != "" {
			var existing internal.User
			db.Where("email = ?", adminEmail).First(&existing)
			if existing.ID == 0 {
				if hashed, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost); err == nil {
					db.Create(&internal.User{Email: adminEmail, Password: string(hashed)})
					log.Println("Seeded admin user:", adminEmail)
				}
			}
		}
	}

	r := gin.Default()

	// CORS middleware — restrict to configured origins instead of "*".
	// ALLOWED_ORIGINS is a comma-separated list; falls back to the known
	// dashboard origins. Chrome extension origins (chrome-extension://...) are
	// always allowed so the Sentinel extension can reach the gateway.
	allowed := parseOrigins(os.Getenv("ALLOWED_ORIGINS"))
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" && (allowed[origin] || strings.HasPrefix(origin, "chrome-extension://")) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Add("Vary", "Origin")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

    //Health Route
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })
    
	// Public routes
	r.POST("/login", handleLogin)
	r.POST("/register", handleRegister)

	// Protected routes
	api := r.Group("/api")
	api.Use(AuthMiddleware())
	{
		api.GET("/stats", handleStats)
		api.POST("/analyze", handleAnalyze)
		api.GET("/logs", func(c *gin.Context) {
			var userLogs []internal.ScanLog
			uid, _ := c.Get("userID")
			db.Where("user_id = ?", uid).
				Order("timestamp desc").
				Find(&userLogs)
			c.JSON(200, userLogs)
		})

		// User profile
		api.GET("/profile", handleGetProfile)
		api.PUT("/profile", handleUpdateProfile)

		// API key management (used by the dashboard)
		api.POST("/keys", handleCreateKey)
		api.GET("/keys", handleListKeys)
		api.DELETE("/keys/:id", handleRevokeKey)
	}

	// Public programmatic API (API-as-a-service): authenticated with an API key
	// (X-API-Key header) and rate-limited per plan tier. See BUSINESS.md.
	v1 := r.Group("/v1")
	v1.Use(APIKeyMiddleware())
	{
		v1.POST("/analyze", handleAnalyze)
	}

	// Use Render's PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	r.Run(":" + port)
}