package main

import (
	"net/http/httptest"
	"testing"
	"github.com/gofiber/fiber/v2"
)

func Test(t *testing.T)  {
	app := Initapp()

	// Request  without  token
	req := httptest.NewRequest("GET", "/check-token", nil) 
	req.Header.Set("Authorization", "")
	resp, _ := app.Test(req)

	if resp.StatusCode != fiber.StatusUnauthorized{
		t.Errorf("Expected status %d , got %d", fiber.StatusUnauthorized, resp.StatusCode)
	}

	// Request with token 
	req = httptest.NewRequest("GET", "/check-token", nil)
	req.Header.Set("Authorization", "Bearear euhwrnv")
	resp, _ =  app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status %d , got %d ", fiber.StatusUnauthorized, resp.StatusCode)
	}

}