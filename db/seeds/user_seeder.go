package seeds

import (
	"go_blog/core/domain/model"
	"go_blog/utils/conv"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedUser(db *gorm.DB) {

	password, err := conv.GenerateHash("password", conv.DefaultParams)

	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password for admin user")
	}

	users := []model.User{
		{
			Name:     "Admin dummy",
			Email:    "admin@gmail.com",
			Address:  "iraq",
			Password: password,
			Role:     "admin",
		},
		{
			Name:     "User dummy",
			Email:    "user@gmail.com",
			Address:  "iran",
			Password: password,
		},
	}

	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		UpdateAll: true,
	}).Create(&users).Error

	if err != nil {
		log.Error().Err(err).Msg("Failed to hash password for admin user")
	} else {
		log.Info().Msg("Users seeded successfully")
	}

}
