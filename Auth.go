package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Authentication(route  fiber.Router, db*gorm.DB){
	route.Post("/register", func (c *fiber.Ctx)error  {
		user := &User{
			Username: c.FormValue("username"),
			Password: c.FormValue("password"),
			
		}
		if user.Username == "" || user.Password == ""{
		   return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
             "error":"username and password required",
		   })  
		}
       hashed,err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	   if err != nil{
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":"Something went wrong failed to hash password please try again",
		})
	   }
	     
	})
	route.Post("/login", func (c *fiber.Ctx)error  {
		return c.SendString("successfuly  login")
	})
}