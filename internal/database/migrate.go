package database

import (
	"moun/internal/common"
	"moun/internal/models"
)

// Migrate runs auto-migrations for all models
func Migrate() error {
	common.LogInfo("Running database migrations...")

	err := DB.AutoMigrate(
		&models.User{},
		&models.Friendship{},
		&models.PreKey{},
		&models.SignedPreKey{},
		&models.InviteCode{},
		&models.Message{},
		&models.Conversation{},
		&models.Post{},
		&models.PostQuota{},
		&models.OTP{},
	)

	if err != nil {
		common.LogError(err, "Failed to run migrations")
		return err
	}

	common.LogInfo("Database migrations completed successfully")
	return nil
}

