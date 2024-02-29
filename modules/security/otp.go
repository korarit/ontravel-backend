package security

import (
	"github.com/gofiber/fiber/v2"

	//function ภายใต้ folder /function
	"backend/modules/security/entities"
	"backend/modules/security/usecase/otp"

	"log"
	"errors"
)

func SendOTPByServer(Type string,Receiver string, UseFor string, IP string) (entities.OTPData, error) {
	
	var otp_data entities.OTPData
	//send SMS
	if Type == "sms" {

		var err error

		otp_data, err = otp.SendSMS(Receiver, IP, UseFor)
		if err != nil {
			log.Println(err)
			return entities.OTPData{}, errors.New("send sms failed")
		}
	} else {
		//send Email
	}

	return otp_data, nil
}

// TextModerationGet is the API handler for /text_moderation GET
func OTPSender(c *fiber.Ctx) error {
	//get text

	var payload entities.OTPSenderAPI

	if err := c.BodyParser(&payload); err != nil {
		log.Println(err)
		return err
	}

	if payload.Type == "" || payload.Receiver == "" {
		//return error
		return c.Status(fiber.StatusBadRequest).SendString("payload is missing")
	}

	if payload.Type == "sms" {

		//send SMS
		otp_data, err := otp.SendSMS(payload.Receiver, c.IP(), payload.UseFor)
		if err != nil {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).SendString("send SMS failed")
		}

		return c.Status(fiber.StatusOK).JSON(otp_data)

	} else if payload.Type == "email" {
		//send Email
	}

	return c.Status(fiber.StatusBadRequest).SendString("type is invalid")
}

func OTPVerify(OTPCode string, Otp string, Receiver string, UseFor string) (bool, error) {

	//verify OTP Code
	result, err := otp.VerifySMS(Otp, OTPCode, Receiver, UseFor)
	if result != true || err != nil {
		return false, err
	}

	return true, nil
}
