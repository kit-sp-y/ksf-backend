package migration

import (
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {
	DataSeed(db)
}
