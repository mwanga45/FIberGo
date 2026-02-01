package main

import (
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(user *User)(string, error){
	secrete := ([]byte("Secrete-key-for-token"))
	method := jwt.SigningMethodHS256
	Claims := jwt.MapClaims{
		"username":user.Username,
		"ID":user.ID,
		"exp":time.Now().Add(time.Hour *168).Unix(),

	}
	token,err := jwt.NewWithClaims(method, Claims).SignedString(secrete)


	if err != nil {
		log.Fatal("failde to generate an  token")
	}
	return  token,nil


}