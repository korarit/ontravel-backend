package place

import (
	"strconv"
	"github.com/gofiber/fiber/v2"


	"backend/modules/place/repository/mongodb/get"
)

func GetPlaceById(c *fiber.Ctx) error {

	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "id is not have value"})
	}

	//convert string to int64
	place_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "place_id is not a number or invalid"})
	}


	//get data from db
	place_data, err := get.GetPlaceById(place_id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": place_data})
}