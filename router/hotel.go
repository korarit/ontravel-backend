package router

import (
	"github.com/gofiber/fiber/v2"
	"backend/modules/hotel"

)

// Router is a function that return fiber app
func RouterHotel(router fiber.Router) {

	// search place by keyword (GET /search?keyword=)
	router.Get("/search", hotel.Search)

	// recommend place (GET /recommend?limit=)
	router.Get("/recommend", hotel.Recommend)

	// get place by id (GET /:id)
	router.Get("/:id", hotel.GetHotelById)

	// create place (POST /)
	router.Post("/", hotel.Created)
	
	
	// router.Put("/:id", place.Edit)
	// router.Delete("/:id", place.Delete)


}