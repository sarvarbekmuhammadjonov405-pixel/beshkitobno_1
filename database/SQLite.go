package database

import (
	"beshkitob_no1/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func SQLite() {

	db, err := gorm.Open(sqlite.Open("bk_v2.db"))
	if err != nil {
		log.Fatalf("%#v", err)
	}

	DB = db

	migration()

	SeedAdminData()
}

func migration() {
	err := DB.AutoMigrate(
		&models.Book{},
		&models.Admin{},
	)

	if err != nil {
		log.Fatalf("%#v", err)
	}
}
