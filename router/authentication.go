package router

import (
	"github.com/gofiber/fiber/v2"
	"backend/modules/authentication"
)

// Router is a function that return fiber app
func RouterAuthentication(router fiber.Router) {
	router.Post("/register_user", authentication.RegisterUserNormal)
	
	//แสดงข้อมูล user
	router.Get("/user", authentication.DataUserNormal)
	//แก้ไขข้อมูล user
	router.Put("/user", authentication.EditUserNormal)
	//แก้ไขข้อมูล user
	router.Put("/user/edit_img", authentication.EditProfileImg)
	//ลบ user
	router.Delete("/user", func(c *fiber.Ctx) error {
		return c.SendString("user")
	})

	//Login
	router.Post("/login", authentication.LoginUserNormal)

	//session
	router.Get("/session", authentication.SessionUserNormal)

	//Logout
	router.Delete("/logout", authentication.LogoutUserNormal)

	//Forgot Password get OTP
	router.Post("/forgotpassword/get_otp", authentication.ForgetPassword_GetOTP)

	//Forgot Password
	router.Put("/forgotpassword", authentication.ForgetPassword_UserNormal)
}