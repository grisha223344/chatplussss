package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primary_key" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Avatar      string    `gorm:"default:null" json:"avatar"`
	Description string    `gorm:"type:text;default:null" json:"description"`
	Age         int       `gorm:"default:null" json:"age"`
	Country     string    `gorm:"default:null" json:"country"`
	Gender      string    `gorm:"default:null" json:"gender"`
	Email       string    `gorm:"uniqueIndex;not null" json:"email"`
	Password    string    `gorm:"not null" json:"-"`
	Phone       string    `gorm:"default:null" json:"phone"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Token     string    `gorm:"type:text;not null;uniqueIndex" json:"token"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"user"`
}

type Message struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	UserIdFrom uuid.UUID `gorm:"type:uuid;not null" json:"user_id_from"`
	UserIdTo   uuid.UUID `gorm:"type:uuid;not null" json:"user_id_to"`
	IsRead     bool      `gorm:"default:false" json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`

	// Relationships
	User User `gorm:"foreignKey:UserIdFrom;foreignKey:UserIdTo" json:"user"`
}
