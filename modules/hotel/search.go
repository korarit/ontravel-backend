package hotel

import (
	"github.com/gofiber/fiber/v2"


	"backend/modules/hotel/usecase/get"

)

func Search(c *fiber.Ctx) error {
	search_keyword := c.Query("keyword")
	if search_keyword == "" {
		return c.Status(400).JSON(fiber.Map{"message": "Please provide a keyword","success": false})
	}

	places, err := get.SearchHotel(search_keyword)
	if err != nil {
		if err.Error() == "not found place with keyword" {
			return c.Status(404).JSON(fiber.Map{"message": "Not found place with keyword","success": false})
		} else{
			return c.Status(500).JSON(fiber.Map{"message": "Internal Server Error","success": false})
		}
	}

	return c.Status(200).JSON(fiber.Map{"data": places,"success": true})

}