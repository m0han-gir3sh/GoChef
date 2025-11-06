package main

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

var DB *gorm.DB

func ConnectDatabase() {

	dsn := fmt.Sprintf("host=%s user=%s dbname=%s password=%s sslmode=disable", "localhost", "user", "gochef_db", "superops")
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		os.Exit(1)
	}
	fmt.Println("Database connection successfully opened.")
	err = DB.AutoMigrate(&User{}, &Allergy{})
	if err != nil {
		fmt.Println("Failed to migrate database:", err)
		os.Exit(1)
	}
	fmt.Println("Database successfully migrated.")
}
