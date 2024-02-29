package contentSafety

import (
	"github.com/gofiber/fiber/v2"

	//function ภายใต้ folder /function
	"backend/modules/contentSafety/entities"
	"backend/modules/contentSafety/usecase"

	"container/list"
	"log"
)

// TextModerationGet is the API handler for /text_moderation GET
func TextCheck(c *fiber.Ctx) error {
	//get text

	var payload entities.InputsafetyTextType

	if err := c.BodyParser(&payload); err != nil {
		log.Println(err)
		return err
	}

	log.Println(payload.Input)
	if len(payload.Input) == 0 {
		//return error
		return c.Status(fiber.StatusBadRequest).SendString("text is missing")
	} else {
		
		list_data := list.New()
		for _, text := range payload.Input {
			data, err := usecase.ContentTextSafety(text)
			if err != nil {
				//return error
				return c.Status(fiber.StatusInternalServerError).SendString("data error")
			} else {
				list_data.PushBack(data)
			}
		}

		// Convert the list to a slice
		var s []interface{}
		for e := list_data.Front(); e != nil; e = e.Next() {
			s = append(s, e.Value)
		}

		return c.Status(fiber.StatusOK).JSON(s)

	}
}
