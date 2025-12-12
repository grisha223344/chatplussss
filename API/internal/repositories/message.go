package repositories

import (
	"chatplus/internal/models"
	"chatplus/pkg/db"

	"github.com/google/uuid"
)

type MessageRepository struct {
	Db *db.Db
}

func NewMessageRepository(database *db.Db) *MessageRepository {
	return &MessageRepository{
		Db: database,
	}
}

func (messageRepository *MessageRepository) Create(userIdFrom uuid.UUID, userIdTo uuid.UUID, content string) (*models.Message, error) {
	message := &models.Message{
		UserIdFrom: userIdFrom,
		UserIdTo:   userIdTo,
		Content:    content,
	}

	if err := messageRepository.Db.Table("messages").Create(message).Error; err != nil {
		return nil, err
	}

	return message, nil
}

func (messageRepository *MessageRepository) GetList(userId uuid.UUID) (*[]models.Message, error) {
	var messages []models.Message

	result := messageRepository.Db.Table("messages").Where("user_id_from = ?", userId).Or("user_id_to = ?", userId).Find(&messages)
	if result.Error != nil {
		return nil, result.Error
	}

	return &messages, nil
}
