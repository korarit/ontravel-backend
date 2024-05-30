package authentication

import (
	"github.com/gofiber/fiber/v2"
	"net/http"

	//function ภายใต้ folder /function
	"backend/modules/authentication/entities"
	"backend/modules/authentication/usecase/register"

	"strings"
)

func RegisterUserNormal(c *fiber.Ctx) error {

	// เช็ค payload ว่ามีข้อมูลครบหรือไม่ ที่บังคับ
	if c.FormValue("username") == "" || c.FormValue("name") == "" ||
		c.FormValue("last_name") == "" || c.FormValue("phone_number") == "" ||
		c.FormValue("password") == "" || c.FormValue("otp") == "" ||
		c.FormValue("otp_code") == "" {
		//return error
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "payload is missing data not complete"})
	}

	//get interest
	interest := c.FormValue("interests")
	// string to array
	var ListInterests []string
	//check if interest is not empty
	if interest != "" {
		ListInterests = strings.Split(interest, ",")
	}

	profileImgFile, errProFile := c.FormFile("profile_img")
	switch errProFile {
		case nil:
			//do nothing
		case http.ErrMissingFile:
			profileImgFile = nil
	}

	data := entities.RegisterAPI{
		Username:       c.FormValue("username"),
		Name:           c.FormValue("name"),
		LastName:       c.FormValue("last_name"),
		ProfileImg:     profileImgFile,
		Province:       c.FormValue("province"),
		Email:          c.FormValue("email"),
		PhoneNumber:    c.FormValue("phone_number"),
		Password:       c.FormValue("password"),
		Interests:      ListInterests,
		OTP:            c.FormValue("otp"),
		OTPCode:        c.FormValue("otp_code"),
		Provider:       c.FormValue("provider"),
		ProviderAuthID: c.FormValue("provider_auth_id")}

	//call usecase

	result, err := register.NormalUserRegister(data, c.Context())
	if err != nil {
		//return error
		if err.Error() == "payload is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "otp is missing" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "encrypt password failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "insert to db failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "upload file failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "get file url failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "generate login token failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		} else if err.Error() == "create time failed" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

	}

	return c.Status(fiber.StatusOK).JSON(result)
}
