package main

import (

	"log"



	"github.com/gofiber/fiber/v2"
)


 func main(){
   app := Initapp()
   log.Fatal(app.Listen(":3000"))
 }
 func Initapp() *fiber.App  {
	app :=  fiber.New()
	

    // app.Get("/", func (c *fiber.Ctx)error  {
	// 	return  c.SendString("hello go  fiber Im new here")
	// })

    //   Testing  

	// app.Get("/check-token", func (c *fiber.Ctx)error  {
	// 	token :=  c.Get("Authorization")

	// 	if token  == ""{
	// 		return  c.SendStatus(fiber.StatusUnauthorized)
	// 	}
	// 	return  c.SendStatus(fiber.StatusOK)
	// })

	// GO fiber   also can be able to serve  css , Html  files 
	// app.Static("/", "./public")

	// Create  Group  of the Routes that  share same middleware 

	// app.Route("/user", func(api fiber.Router) {
	// 	api.Get("/", func (c *fiber.Ctx)error  {
	// 		return c.SendString("All users")
	// 	})
	// 	api.Post("/", func (c *fiber.Ctx)error  {
	// 		return c.SendString("User created")
	// 	})
	// 	api.Delete("/:id", func (c *fiber.Ctx)error  {
	// 		return c.SendString("successfuly remove user with id" + c.Params("id"))
	// 	})
	// 	api.Patch("/:id", func (c *fiber.Ctx)error  {
	// 		return c.SendString("user x with id " + c.Params("id"))
	// 	})
	// })
	

	// ctx  
	 
	// Params 

	// app.Get("store/:names/:product", func (c *fiber.Ctx)error  {
	// 	params := c.AllParams()
    //     fmt.Println(params["names"])
	// 	fmt.Println(params["product"])
	// 	// return  c.SendStatus(fiber.StatusOK)
	// 	return  c.SendString(params["names"]+" Expect  to get this "+" " + params["product"])
	// })

	
    //  BodyParser

	// app.Post("/", func (c *fiber.Ctx)error  {
	// 	type Person struct{
	// 		Name  string `json:"name"`
	// 		Pass string `json:"pass"`
	// 	}
	// 	p := new(Person)

	// 	if err := c.BodyParser(p);err != nil{
	// 		return  err
	// 	}
	// 	return   c.Status(fiber.StatusOK).JSON(fiber.Map{
	// 		"name": p.Name,
	// 		"pass":p.Pass,
	// 	})
	// })

	// app.Post("/", func (c *fiber.Ctx)error  {
	// 	type  Product struct {
	// 		Name string `json:"name"`
	// 		Price string `json:"price"`
	// 	} 

	// 	p := new(Product)

	// 	if err := c.BodyParser(p);err != nil{
	// 		return  err
	// 	}
	// 	return  c.Status(fiber.StatusOK).JSON(fiber.Map{
	// 		"Productname": p.Name,
	// 		"Productprice": p.Price,
	// 	})
	// })
// //  create  cookies 
// 	app.Get("/login", func (c *fiber.Ctx)error  {
// 		cookies := new(fiber.Cookie)
// 		cookies.Name = "username"
// 		cookies.Value = "John Doe"
// 		cookies.Expires = time.Now().Add(24 *time.Hour)
// 		cookies.MaxAge = 100
// 		c.Cookie(cookies)
// 	return c.SendStatus(fiber.StatusOK) 
// 	})   

// 	// We can Also  find the cookies 
// 	app.Get("/check-cookies", func (c *fiber.Ctx)error  {
// 		fmt.Println("username", c.Cookies("username", "no  cookies  was found"))
//       return c.SendStatus(fiber.StatusOK)
// 	})

// 	//  we can be able to clear  also cookies 

// 	app.Get("/clearCookies", func (c *fiber.Ctx)error  {
// 		c.ClearCookie()
// 		return  c.SendStatus(fiber.StatusOK)
// 	})

//     // Cookies Parser 
// 	app.Get("/cookiesparser", func (c *fiber.Ctx)error  {
// 		type AuthCookies struct{
// 			Name string `cookie:"username"`
// 			Value string `cookie:"value"`
// 		}

// 		Auth := new(AuthCookies)
// 		if err := c.CookieParser(Auth);err != nil{
// 			return  err
// 		}
// 		fmt.Println("username",Auth.Name )
// 		fmt.Println("value", Auth.Value)

// 		return  c.SendStatus(fiber.StatusOK)

// 	}) 

	// ParserInt

	// app.Get("/:username/:id", func (c *fiber.Ctx)error  {
	// 	name := c.Params("username")
	// 	id,_ := strconv.Atoi(c.Params("id"))

	// 	return  c.Status(fiber.StatusOK).JSON(fiber.Map{
	// 		"name": name,
	// 		"id":id,    
	// 	}) 
	// })

// Data base initialization 

db:= InitilizedDB()

// create Grouped Auth middleware
Authentication(app.Group("/auth"), db)
	return  app
 }