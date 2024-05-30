package authentication

import (
	"log"

	"github.com/gofiber/fiber/v2"
	//function ภายใต้ folder /function
	"backend/modules/authentication/usecase/forget"

	"backend/modules/security"
	"backend/modules/authentication/entities"
)

func HaveUser(c *fiber.Ctx) error {
	var payload entities.HaveUserRequest
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing"})
	}

	result, err := forget.CheckHaveUser(payload, c.Context())

	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "not found user" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}
	return c.Status(fiber.StatusOK).JSON(result)

}

func ForgetPassword_GetOTP(c *fiber.Ctx) error {
	var payload entities.HaveUserRequest
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing"})
	}

	result, err := forget.CheckHaveUser(payload, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "not found user" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}
	if !result.Success  {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": "not found user"})
	}

	var OTPType string
	if payload.Type == "phone" {
		OTPType = "sms"
	} else {
		OTPType = "email"
	}

	//send otp
	otp_data,err := security.SendOTPByServer(OTPType, payload.Username, "forget", c.IP())
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(otp_data)

}

func ForgetPassword_UserNormal(c *fiber.Ctx) error {

	// body parser
	var payload entities.ForgetAPI
	if err := c.BodyParser(&payload); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing"})
	}

	//verify OTP
	check_otp, err := security.OTPVerify(payload.OTPCode, payload.OTP, payload.Username, "forget")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
	}
	if !check_otp {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "OTP is invalid"})
	}
	

	result, err := forget.ForgetPassword_User(payload, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "not found user" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "update password failed" {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}

	//log.Println("Login session")
	return c.Status(fiber.StatusOK).JSON(result)
}
