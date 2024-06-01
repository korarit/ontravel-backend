package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"backend/modules/contentSafety"
	"backend/modules/security"

	"backend/router"

	_ "github.com/joho/godotenv/autoload"
)

// func Handler(w http.ResponseWriter, r *http.Request) {
// 	log.Println(r.RequestURI)
// 	log.Println(r.URL.String())
// 	r.RequestURI = r.URL.String()
// 	Main().ServeHTTP(w, r)
// }

func main() {
	app := fiber.New()

	app.Use(cors.New())
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	group_moderation := app.Group("/contentSafety")
	group_moderation.Post("/text", func(c *fiber.Ctx) error {
		return contentSafety.TextCheck(c)
	})

	group_security := app.Group("/security", security.BotVeifyMiddleware)
	group_security.Post("/otp", func(c *fiber.Ctx) error {
		return security.OTPSender(c)
	})

	////////////////////////// Authentication //////////////////////////
	group_athentication := app.Group("/authentication")
	router.RouterAuthentication(group_athentication)

	////////////////////////// Places //////////////////////////
	group_place := app.Group("/place")
	router.RouterPlace(group_place)

	////////////////////////// Hotel //////////////////////////
	group_hotel := app.Group("/hotel")
	router.RouterHotel(group_hotel)

	log.Println("server runing on port: " + os.Getenv("PORT"))
	http.ListenAndServe(":"+os.Getenv("PORT"), adaptor.FiberApp(app))

	// return adaptor.FiberApp(app)
}
