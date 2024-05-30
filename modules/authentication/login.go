package authentication

import (

	"github.com/gofiber/fiber/v2"
	//function ภายใต้ folder /function
	"backend/modules/authentication/entities"
	"backend/modules/authentication/usecase/login"
)

func LoginUserNormal(c *fiber.Ctx) error {

	// body parser
	var payload entities.LoginAPI
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "cannot parse payload"})
	}

	result, err := login.NormalUserLogin(payload, c.Context())
	if err != nil {
		//return error
		if err.Error() == "payload is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "generate login token failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "add login token failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "load location failed" {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid username or password" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "update login time failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else{
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}

	//log.Println("Login Success2", result)
	return c.Status(fiber.StatusOK).JSON(result)
}
