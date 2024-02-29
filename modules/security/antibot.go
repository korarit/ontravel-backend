package security

import (
	"github.com/gofiber/fiber/v2"

	"backend/modules/security/repository/api"
)


func BotVeifyMiddleware(c *fiber.Ctx) error {
	token := c.Get("Turnstile-Token")

	if token == "" {
		return c.Status(fiber.StatusBadRequest).SendString("token is missing")
	}

	res, err := api.TurnstileVeify(token)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("turnstile error")
	}

	if res.Success == true {
		return c.Next()
	}else{
		return c.Status(fiber.StatusMethodNotAllowed).SendString("access denied you are a bot")
	}
}