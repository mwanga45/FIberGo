package main

import (
	"github.com/gofiber/fiber/v2/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitilizedDB()*gorm.DB{
	dsn := "host=localhost user=postgres port=5432 password=lynx dbname=practise"
	db,err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil{
		log.Fatal("Failed to connect  to database")
	}
	db.AutoMigrate(&User{})

	return  db

}