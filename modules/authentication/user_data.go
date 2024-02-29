package authentication

import (
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	//function ภายใต้ folder /function
	"backend/modules/authentication/usecase/user_data"
	"backend/modules/authentication/usecase/token_data"
)

func DataUserNormal(c *fiber.Ctx) error {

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
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		} else if err.Error() == "invalid jwt token" {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		} else if err.Error() == "invalid username or password" {
			return c.Status(fiber.StatusUnauthorized).SendString(err.Error())
		} else {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
	}

	result, err := user_data.GetUserData(user_id, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "invalid username or password" {
			return c.Status(fiber.StatusUnauthorized).SendString(err.Error())
		} else {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

	}

	//log.Println("Login session")
	return c.Status(fiber.StatusOK).JSON(result)
}
