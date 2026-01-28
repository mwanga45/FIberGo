package main
 import "github.com/gofiber/fiber/v2"

 func main()  {
	app :=  fiber.New()

    // app.Get("/", func (c *fiber.Ctx)error  {
	// 	return  c.SendString("hello go  fiber Im new here")
	// })

	// GO fiber   also can be able to serve  css , Html  files 
	// app.Static("/", "./public")

	// Create  Group  of the Routes that  share same middleware 

	app.Route("/user", func(api fiber.Router) {
		api.Get("/", func (c *fiber.Ctx)error  {
			return c.SendString("All users")
		})
		api.Post("/", func (c *fiber.Ctx)error  {
			return c.SendString("User created")
		})
		api.Delete("/:id", func (c *fiber.Ctx)error  {
			return c.SendString("successfuly remove user with id" + c.Params("id"))
		})
		api.Patch("/:id", func (c *fiber.Ctx)error  {
			return c.SendString("user x with id " + c.Params("id"))
		})
	})



	app.Listen(":3000")
 }