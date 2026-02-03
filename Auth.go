package main

import (


	"github.com/gofiber/fiber/v2"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Authentication(route fiber.Router, db *gorm.DB) {
	route.Post("/register", func(c *fiber.Ctx) error {
	    req :=new(User)

	   if err := c.BodyParser(req);err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":"Invalid request body",
		})
	   }

		if req.Username == "" || req.Password == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "username and password required",
			})
		}
		// hash  the password
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		req.Password = string(hashed)
		db.Create(req)

		// create token 
		token, err := GenerateToken(req)

		if err != nil{
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":err.Error(),
			})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			 "token":token,
		})

	})
	route.Post("/login", func(c *fiber.Ctx) error {
		req := new(User)

		if err := c.BodyParser(req); err != nil{
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":"Bad Request",
			})
		}
		if req.Username == "" || req.Password == ""{
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":"username and password both required",
			})
		}
		var user User
		db.Where("username = ?", req.Username).First(&user)
		
		if user.ID == 0{
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":"User is not found",
			})
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password));err != nil{
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Incorrect username or password",
			})
		}
		token,err := GenerateToken(req)

		if err != nil{
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":err.Error(),
			})
		}

		
		
		return  c.Status(fiber.StatusOK).JSON(fiber.Map{
			"successfuly":"successfuly login",
			"token":token,
		})
	})
}
