package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ephy-lab/ai-db-assistant/internal/config"
	"github.com/ephy-lab/ai-db-assistant/internal/models"
	"github.com/ephy-lab/ai-db-assistant/pkg/jwt"
	"github.com/ephy-lab/ai-db-assistant/pkg/password"
	"github.com/ephy-lab/ai-db-assistant/pkg/response"
	"github.com/ephy-lab/ai-db-assistant/pkg/logger"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)



type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

type SignupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponseRegister struct {
	User  *models.User `json:"user"`
}

type AuthResponseLogin struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	logger.Init()
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "Name, email, and password are required")
		return
	}

	// Check if user exists
	var existingUser models.User
	if err := h.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		response.Error(w, http.StatusConflict, "User with this email already exists")
		return
	}
	if err := h.db.Where("name = ?", req.Name).First(&existingUser).Error; err == nil {
		response.Error(w, http.StatusConflict, "This name is already taken")
		return
	}

	// Hash password
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Create user
	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := h.db.Create(&user).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			response.Error(w, http.StatusConflict, "A user with this name or email already exists")
			return
		}
		logger.Error("Failed to create user", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to create user")
		return
	}


	response.Success(w, http.StatusCreated, "User created successfully", AuthResponseRegister{
		User:  &user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	// Find user
	var user models.User
	if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		response.Error(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Verify password
	if !password.Verify(user.Password, req.Password) {
		response.Error(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Generate token
	token, err := jwt.GenerateToken(user.ID, h.cfg.JWTSecret, h.cfg.JWTExpiry)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	response.Success(w, http.StatusOK, "Login successful", AuthResponseLogin{
		Token: token,
		User:  &user,
	})
}