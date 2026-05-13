package cmd

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func getDB() (*gorm.DB, error) {
	return gorm.Open(sqlite.Open("./data/data.db"), &gorm.Config{})
}
