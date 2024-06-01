package hotel

import (
	"github.com/gofiber/fiber/v2"

	"strconv"

	"backend/modules/hotel/usecase/get"

)

func Recommend(c *fiber.Ctx) error {

	limit_count := c.Query("limit")
	if limit_count == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "limit is not have value"})
	}

	//convert string to int64
	limit, err := strconv.ParseInt(limit_count, 10, 64)
	if err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "limit is not a number or invalid"})
	}


	//get data from db
	place_list, err := get.GetRecommendHotel(limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": place_list, "count": len(place_list)})
}