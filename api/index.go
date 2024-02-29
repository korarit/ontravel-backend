package handler

import (
	"log"
	"os"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"backend/modules/contentSafety"
	"backend/modules/security"

	"backend/modules/authentication"

	_ "github.com/joho/godotenv/autoload"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.RequestURI)
	log.Println(r.URL.String())
	r.RequestURI = r.URL.String()
	Main().ServeHTTP(w, r)
}

func Main() http.HandlerFunc {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: os.Getenv("ALLOW_DOMAIN_CONNECT"),
		AllowHeaders: "*",
	}))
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

	////////////////////////// Authentication  //////////////////////////
	group_athentication := app.Group("/authentication")

	// Register
	//สร้าง user ใหม่
	group_athentication.Post("/register_user", func(c *fiber.Ctx) error {
		return authentication.RegisterUserNormal(c)
	})
	//แสดงข้อมูล user
	group_athentication.Get("/user", func(c *fiber.Ctx) error {
		return authentication.DataUserNormal(c)
	})
	//แก้ไขข้อมูล user
	group_athentication.Put("/user", func(c *fiber.Ctx) error {
		return authentication.EditUserNormal(c)
	})
	//แก้ไขข้อมูล user
	group_athentication.Put("/user/edit_img", func(c *fiber.Ctx) error {
		return authentication.EditProfileImg(c)
	})
	//ลบ user
	group_athentication.Delete("/user", func(c *fiber.Ctx) error {
		return c.SendString("user")
	})

	//Login
	group_athentication.Post("/login", func(c *fiber.Ctx) error {
		return authentication.LoginUserNormal(c)
	})

	//session
	group_athentication.Get("/session", func(c *fiber.Ctx) error {
		return authentication.SessionUserNormal(c)
	})

	//Logout
	group_athentication.Delete("/logout", func(c *fiber.Ctx) error {
		return authentication.LogoutUserNormal(c)
	})

	//Forgot Password get OTP
	group_athentication.Post("/forgotpassword/get_otp", func(c *fiber.Ctx) error {
		return authentication.ForgetPassword_GetOTP(c)
	})

	//Forgot Password
	group_athentication.Put("/forgotpassword", func(c *fiber.Ctx) error {
		return authentication.ForgetPassword_UserNormal(c)
	})

	// log.Println("server runing on port: " + os.Getenv("PORT"))
	// http.ListenAndServe(":"+os.Getenv("PORT"), adaptor.FiberApp(app))

	return adaptor.FiberApp(app)
}
