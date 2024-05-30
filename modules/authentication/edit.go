package authentication

import (
	"log"
	"strings"
	"net/http"

	"github.com/gofiber/fiber/v2"
	//function ภายใต้ folder /function
	"backend/modules/authentication/entities"
	"backend/modules/authentication/usecase/edit_user"
	"backend/modules/authentication/usecase/token_data"
)

func EditUserNormal(c *fiber.Ctx) error {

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
		if err.Error() == "payload login is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid jwt token" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "invalid username or password" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
	}

	// body parser
	var payload entities.EditUserAPI
	if err := c.BodyParser(&payload); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "cannot parse payload"})
	}

	//check payload
	if payload.Key == "" || payload.NewValue == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing"})
	}

	result, err := edit_user.EditUserData(user_id, payload.Key, payload.NewValue, c.Context())
	if err != nil {
		log.Println(err)
		//return error
		if err.Error() == "can't update user data" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}

	//log.Println("Login session")
	return c.Status(fiber.StatusOK).JSON(result)
}

func EditProfileImg(c *fiber.Ctx) error{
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
		} else if err.Error() == "invalid username or password" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}
	}

	profileImgFile, errProFile := c.FormFile("image")
	switch errProFile {
		case nil:
			//do nothing
		case http.ErrMissingFile:
			profileImgFile = nil
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "cannot parse payload"})
	}

	result, err := edit_user.EditUserImage(user_id, profileImgFile, c.Context())
	if err != nil{
		log.Println(err)
		//return error
		if err.Error() == "can't update user data" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else {

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}
	
	return c.Status(fiber.StatusOK).JSON(result)
}