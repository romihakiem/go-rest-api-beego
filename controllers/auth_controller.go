package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/beego/beego/v2/server/web"

	"go-rest-api-beego/config"
	"go-rest-api-beego/middleware"
	"go-rest-api-beego/models"
	"go-rest-api-beego/utils"
)

type AuthController struct {
	web.Controller
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register - POST /api/auth/register
func (c *AuthController) Register() {
	var req RegisterRequest
	if err := json.NewDecoder(c.Ctx.Request.Body).Decode(&req); err != nil {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Name == "" || req.Email == "" || req.Password == "" {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Name, email and password are required")
		return
	}
	if len(req.Password) < 6 {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Password must be at least 6 characters")
		return
	}

	var existing models.User
	if err := config.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		utils.Fail(&c.Controller, http.StatusConflict, "Email is already registered")
		return
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to process password")
		return
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		Role:     models.RoleUser,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to create user")
		return
	}

	utils.Success(&c.Controller, http.StatusCreated, "Registration successful", user)
}

// Login - POST /api/auth/login
func (c *AuthController) Login() {
	var req LoginRequest
	if err := json.NewDecoder(c.Ctx.Request.Body).Decode(&req); err != nil {
		utils.Fail(&c.Controller, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		utils.Fail(&c.Controller, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, err := utils.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		utils.Fail(&c.Controller, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	utils.Success(&c.Controller, http.StatusOK, "Login successful", map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// Me - GET /api/auth/me (protected)
func (c *AuthController) Me() {
	userID, _, ok := middleware.RequireAuth(&c.Controller)
	if !ok {
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(&c.Controller, http.StatusNotFound, "User not found")
		return
	}

	utils.Success(&c.Controller, http.StatusOK, "User profile fetched", user)
}
