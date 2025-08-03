package database

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

/**
 * initalize database
 */
func Init() (*gorm.DB, error) {
	fmt.Println("Initailizing database...")
	db, err := gorm.Open(sqlite.Open("monogatari.db"), &gorm.Config{})

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	dbErr := db.AutoMigrate(&User{})

	if dbErr != nil {
		fmt.Println(dbErr)
		return nil, err
	}

	return db, nil

}
