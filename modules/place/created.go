package place

import (
	"log"
	"strings"
	"encoding/json"

	"github.com/gofiber/fiber/v2"

	"backend/modules/authentication/usecase/token_data"


	"backend/modules/place/entities"
	"backend/modules/place/usecase/created"
)

func Created(c *fiber.Ctx) error {

	// body parser
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "token is missing"})
	}

	jwtToken := strings.TrimPrefix(token, "Bearer ")
	user_id, err := token_data.CheckToken(jwtToken, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "payload login is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid jwt token" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "login data is not valid" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	// เช็ค payload ว่ามีข้อมูลครบหรือไม่ ที่บังคับ
	if form.Value["place_data"] == nil || form.File["image_files"] == nil {
		//return error
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing data not complete"})
	}

	placeInput := form.Value["place_data"][0]

	var placeData entities.PlaceData

	//place data
	err_json := json.Unmarshal([]byte(placeInput), &placeData)
	if err_json != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err_json.Error()})
	}

	result, err := created.CreatedPlace(user_id, placeData, form.File["image_files"], c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "can't create place" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "can't create place"})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true,"message": result})
}