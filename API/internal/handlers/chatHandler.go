package handlers

import (
	"chatplus/internal/payload/DTO/Repository"
	"chatplus/internal/payload/request"
	"chatplus/internal/repositories"
	"chatplus/internal/services"
	"chatplus/pkg/db"
	"chatplus/pkg/minio"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	db                *db.Db
	fileService       *services.FileService
	userRepository    *repositories.UserRepository
	messageRepository *repositories.MessageRepository
}

func NewChatHandler(db *db.Db, minio *minio.Minio) *ChatHandler {
	return &ChatHandler{
		db:                db,
		fileService:       services.NewFileService(minio),
		userRepository:    repositories.NewUserRepository(db),
		messageRepository: repositories.NewMessageRepository(db),
	}
}

func (h *ChatHandler) GetUsers(c *gin.Context) {
	data := h.userRepository.GetList()

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func (h *ChatHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	uuid, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	userGetOneDTO := Repository.UserGetOneDTO{
		ID: uuid,
	}

	data, _ := h.userRepository.GetOne(&userGetOneDTO)

	c.JSON(http.StatusOK, data)
}

func (h *ChatHandler) Profile(c *gin.Context) {
	userId, _ := c.Get("userID")
	userName, _ := c.Get("username")
	userEmail, _ := c.Get("email")

	c.JSON(http.StatusOK, gin.H{
		"userId":    userId,
		"userName":  userName,
		"userEmail": userEmail,
	})
}

func (h *ChatHandler) ProfileChange(c *gin.Context) {
	var profileRequest request.ProfileRequest
	if err := c.Bind(&profileRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if profileRequest.Avatar.Size > 10<<20 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Файл слишком большой. Максимальный размер: 10MB",
		})
		return
	}

	// Генерируем уникальное имя для хранения аватара
	avatarPath := h.fileService.GenerateObjectName(profileRequest.Avatar.Filename)
	userId, _ := c.Get("userID")

	// Сохраняем файл в MinIO
	err := h.fileService.UploadFile(c.Request.Context(), &profileRequest.Avatar, avatarPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка при сохранении аватара: " + err.Error(),
		})
		return
	}

	_, err = h.userRepository.Update(userId.(string), Repository.UserUpdateDTO{
		Name:        profileRequest.Name,
		Avatar:      avatarPath,
		Age:         profileRequest.Age,
		Description: profileRequest.Description,
		Country:     profileRequest.Description,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusCreated, profileRequest)
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	var messageRequest request.SendMessageRequest
	if err := c.Bind(&messageRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	authUserId, _ := c.Get("userID")

	result, _ := h.messageRepository.Create(authUserId.(uuid.UUID), messageRequest.UserIdTo, messageRequest.Content)

	c.JSON(http.StatusCreated, result)
}

func (h *ChatHandler) GetMessages(c *gin.Context) {

}

func (h *ChatHandler) GetMessagesForUser(c *gin.Context) {
	userId := c.Param("userId")
	userUUID, err := uuid.Parse(userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	data, _ := h.messageRepository.GetList(userUUID)

	c.JSON(http.StatusCreated, data)
}

func (h *ChatHandler) GetFile(c *gin.Context) {
	fileName := c.Query("filename")

	url, err := h.fileService.GetFileURL(c.Request.Context(), fileName, time.Hour)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Файл не найден",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url": url,
	})
}
