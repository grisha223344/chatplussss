package repositories

import (
	"chatplus/internal/models"
	"chatplus/internal/payload/DTO/Repository"
	"chatplus/pkg/db"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRepository struct {
	Db *db.Db
}

func NewUserRepository(database *db.Db) *UserRepository {
	return &UserRepository{
		Db: database,
	}
}

func (userRepository *UserRepository) GetList() []models.User {
	var users []models.User
	userRepository.Db.Table("users").Find(&users)

	return users
}

func (userRepository *UserRepository) GetOne(userGetOneDTO *Repository.UserGetOneDTO) (*models.User, error) {
	var user models.User
	result := userRepository.Db.Table("users").Session(&gorm.Session{}) // .Where("id = ?", id).First(&user)

	uuid := userGetOneDTO.ID.String()
	if uuid != "00000000-0000-0000-0000-000000000000" {
		result = result.Where("id = ?", uuid)
	}
	if userGetOneDTO.Email != "" {
		result = result.Where("email = ?", userGetOneDTO.Email)
	}

	result.First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (userRepository *UserRepository) Create(name string, email string, password string, age int) (*models.User, error) {
	var existingUser models.User
	if err := userRepository.Db.Table("users").Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("user with this email or username already exists")
	}

	// Hash password
	passwordBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	hashedPassword := string(passwordBytes)

	// Create user
	user := &models.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		Age:      age,
	}

	if err := userRepository.Db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (userRepository *UserRepository) Update(userId string, userUpdateDTO Repository.UserUpdateDTO) (*models.User, error) {
	result := userRepository.Db.Table("users").Where("id = ?", userId).Updates(models.User{
		Name:        userUpdateDTO.Name,
		Avatar:      userUpdateDTO.Avatar,
		Description: userUpdateDTO.Description,
		Age:         userUpdateDTO.Age,
		Country:     userUpdateDTO.Country,
		Gender:      userUpdateDTO.Gender,
	})
	if result.RowsAffected == 0 {
		return nil, errors.New("payment data not update")
	}

	return nil, nil
}
