package request

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" form:"email" binding:"required,email"`
	Password string `json:"password" form:"password" binding:"required"`
}

type ProfileRequest struct {
	Name        string               `json:"name" form:"name" binding:"required"`
	Age         int                  `json:"age" form:"age"`
	Description string               `json:"description" form:"description"`
	Gender      string               `json:"gender" form:"gender"`
	Avatar      multipart.FileHeader `json:"avatar" form:"avatar"`
}

type SendMessageRequest struct {
	Content  string    `json:"content" form:"content" binding:"required"`
	UserIdTo uuid.UUID `json:"user_id_to" form:"user_id_to" binding:"required"`
}
