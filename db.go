package main

import (
	"github.com/gofiber/fiber/v2/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)
func InitilizedDB()*gorm.DB{
	testDb := "host=localhost user=postgres port=5432 password=lynx"
	db,err := gorm.Open(postgres.Open(testDb), &gorm.Config{})
	if err != nil{
		log.Fatal("failef  to connect  with database ")
	}
	db.AutoMigrate(&User{})
	return  db
}