package main

import (
	"github.com/gofiber/fiber/v2/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)
func InitilizedDB()*gorm.DB{
	db,err := gorm.Open(postgres.Open(testDb)); err != nil{
		log.Fatal("failed to connect  to the database")
	}
	db.AutoMagrate(&User{})
	return  db
}