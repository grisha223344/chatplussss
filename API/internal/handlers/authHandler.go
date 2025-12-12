package handlers

import (
	"chatplus/config"
	"chatplus/internal/payload/DTO/Repository"
	"chatplus/internal/payload/request"
	"chatplus/internal/payload/response"
	"chatplus/internal/repositories"
	"chatplus/internal/services"
	"chatplus/pkg/db"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Config         *config.Config
	Db             *db.Db
	UserRepository *repositories.UserRepository
	AuthService    *services.AuthService
}

func NewAuthHandler(db *db.Db, config *config.Config) *AuthHandler {
	return &AuthHandler{
		Config:         config,
		Db:             db,
		UserRepository: repositories.NewUserRepository(db),
		AuthService:    services.NewAuthService(config.Token),
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var RegisterRequest request.RegisterRequest
	if err := c.ShouldBindJSON(&RegisterRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.UserRepository.Create(RegisterRequest.Name, RegisterRequest.Email, RegisterRequest.Password, RegisterRequest.Age)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	responseData := response.RegisterResponse{
		ID:    user.ID.String(),
		Name:  user.Name,
		Age:   user.Age,
		Email: user.Email,
	}

	// Generate tokens
	// --

	c.JSON(http.StatusCreated, responseData)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var LoginRequest request.LoginRequest
	if err := c.Bind(&LoginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userGetOneDTO := Repository.UserGetOneDTO{
		Email: LoginRequest.Email,
	}

	user, err := h.UserRepository.GetOne(&userGetOneDTO)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(LoginRequest.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	accessToken, err := h.AuthService.GenerateAccessToken(user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "generate token error"})
		return
	}

	refreshToken, err := h.AuthService.GenerateRefreshToken()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "generate token error"})
		return
	}

	//:todo Add refresh token to db

	h.AuthService.SetAuthCookies(c.Writer, accessToken, refreshToken, h.Config)

	responseData := response.LoginResponse{
		UserID:       user.ID.String(),
		Username:     user.Name,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	c.JSON(http.StatusOK, responseData)
}
