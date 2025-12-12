package repositories

import (
	"chatplus/pkg/db"
)

type RefreshTokenRepository struct {
	Db *db.Db
}

func NewRefreshTokenRepository(database *db.Db) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		Db: database,
	}
}

/*func (refreshTokenRepository *RefreshTokenRepository) Create(userId uuid.UUID) (*models.RefreshToken, error) {
	token := GenerateRefreshToken

	refreshToken := models.RefreshToken{
		UserID:    userId,
		Token:     token,
		ExpiresAt: time.Now().Add(time.Hour * 24),
	}
	result := refreshTokenRepository.Db.Table("refresh_tokens").Create(&refreshToken)
	if result.Error != nil {
		return nil, result.Error
	}

	return &refreshToken, nil
}*/
