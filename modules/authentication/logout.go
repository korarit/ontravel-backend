package authentication

import (
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	//function ภายใต้ folder /function
	"backend/modules/authentication/usecase/logout"
	"backend/modules/authentication/usecase/token_data"
)

func LogoutUserNormal(c *fiber.Ctx) error {

	// body parser
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).SendString("token is missing")
	}

	jwtToken := strings.TrimPrefix(token, "Bearer ")

	user_id, err := token_data.CheckToken(jwtToken, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "payload is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid jwt token" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "login data is not valid" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": "login data is not valid"})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
	}

	result, err := logout.NormalUserLogout(jwtToken, user_id, c.Context())
	if err != nil {
		//return error
		if err.Error() == "payload is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid jwt token" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "login data is not valid" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}

	//log.Println("Login session")
	return c.Status(fiber.StatusOK).JSON(result)
}
