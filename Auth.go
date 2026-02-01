package main

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

)

func Authentication(route  fiber.Router, db*gorm.DB){
	route.Post("/register", func (c *fiber.Ctx)error  {
		return c.SendString("registered")
	})
	route.Post("/login", func (c *fiber.Ctx)error  {
		return c.SendString("successfuly  login")
	})
}