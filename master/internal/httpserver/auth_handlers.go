package httpserver

import (
	"net/http"

	"github.com/Ayush-Vish/CloudSync/master/internal/auth"
	"github.com/Ayush-Vish/CloudSync/master/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Register Request
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

// Login Request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// 1. Register Handler
func (s *Server) handleRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hash Password
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		Email:        req.Email,
		PasswordHash: string(hashedBytes),
		Name:         req.Name,
	}

	if err := s.db.Create(&user).Error; err != nil {
		c.JSON(409, gin.H{"error": "Email already exists"})
		return
	}

	c.JSON(201, gin.H{"message": "User registered successfully"})
}

// 2. Login Handler
func (s *Server) handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	}

	// Verify Password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT
	token, err := auth.GenerateJWT(user.ID.String(), auth.Role(user.Role))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	// Set HTTP-Only Cookie
	// Name, Value, MaxAge, Path, Domain, Secure, HttpOnly
	c.SetCookie("auth_token", token, 3600*24, "/", "localhost", false, true)

	c.JSON(200, gin.H{"message": "Login successful", "user": gin.H{"name": user.Name, "email": user.Email}})
}

// 3. Logout Handler
func (s *Server) handleLogout(c *gin.Context) {
	// Overwrite cookie with expired timestamp
	c.SetCookie("auth_token", "", -1, "/", "localhost", false, true)
	c.JSON(200, gin.H{"message": "Logged out"})
}

// 4. Me Handler (Get Current User)
func (s *Server) handleMe(c *gin.Context) {
	// User ID comes from middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	var user models.User
	s.db.First(&user, "id = ?", userID)

	c.JSON(200, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}
