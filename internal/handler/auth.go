package handler

import (
	"errors"
	"net/http"

	"github.com/aircase/auth-service/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler exposes registration and login endpoints.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler builds an AuthHandler.
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// credentials is the shared request body for register and login.
type credentials struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// tokenResponse is returned on a successful login.
type tokenResponse struct {
	Token string `json:"token"`
}

// Register creates a new user account.
//
// @Summary      Register
// @Description  Creates a new user account with an email and password.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      credentials      true  "Email and password"
// @Success      201          {object}  map[string]string
// @Failure      400          {object}  map[string]string
// @Failure      409          {object}  map[string]string
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	u, err := h.svc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not register"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": u.ID.Hex(), "email": u.Email})
}

// Login authenticates a user and returns a JWT.
//
// @Summary      Login
// @Description  Verifies credentials and returns a signed JWT.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      credentials      true  "Email and password"
// @Success      200          {object}  tokenResponse
// @Failure      400          {object}  map[string]string
// @Failure      401          {object}  map[string]string
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not log in"})
		return
	}

	c.JSON(http.StatusOK, tokenResponse{Token: "Bearer " + token})
}
