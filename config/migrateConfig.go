package config

import "crud_project/internal/models"

func MigrateConfig() {
	DB.AutoMigrate(&models.User{})
}
