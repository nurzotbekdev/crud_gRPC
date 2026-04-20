package service

import (
	"crud_project/config"
	"crud_project/internal/models"
	"crud_project/internal/schemas"
	"errors"
)

type UserService interface {
	CreateUser(user *models.User) error
	GetUser(id uint) (*models.User, error)
	GetUsers() ([]models.User, error)
	UpdateUser(id uint, user *schemas.UserUpdate) error
	DeleteUser(id uint) error
}

type userService struct{}

func NewUserService() UserService {
	return &userService{}
}

var (
	ErrEmailAlreadyExists = errors.New("Email already exists")
	ErrUserNotFound       = errors.New("User not found")
	ErrNoFieldsToUpdate   = errors.New("No fields to update")
)

func (s *userService) CreateUser(user *models.User) error {
	var existingUser models.User
	if err := config.DB.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		return ErrEmailAlreadyExists
	}
	return config.DB.Create(user).Error
}

func (s *userService) GetUser(id uint) (*models.User, error) {
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

func (s *userService) GetUsers() ([]models.User, error) {
	var user []models.User
	if err := config.DB.Find(&user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) UpdateUser(id uint, user *schemas.UserUpdate) error {
	var userData models.User
	if err := config.DB.First(&userData, id).Error; err != nil {
		return ErrUserNotFound
	}

	updates := map[string]interface{}{}
	if user.Name != nil {
		updates["name"] = *user.Name
	}
	if user.Surname != nil {
		updates["surname"] = *user.Surname
	}
	if user.Age != nil {
		updates["age"] = *user.Age
	}
	if user.Address != nil {
		updates["address"] = *user.Address
	}
	if user.Email != nil {
		updates["email"] = *user.Email
	}

	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}

	return config.DB.Model(&userData).Updates(updates).Error
}

func (s *userService) DeleteUser(id uint) error {
	var userData models.User
	if err := config.DB.First(&userData, id).Error; err != nil {
		return ErrUserNotFound
	}

	return config.DB.Unscoped().Delete(&userData).Error
}
