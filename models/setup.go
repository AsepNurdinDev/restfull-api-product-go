package models

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "root:281205@tcp(127.0.0.1:3306)/product_db?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	err = database.AutoMigrate(&Product{})
	if err != nil {
		log.Fatal("failed to migrate: ", err)
	}

	DB = database
}
