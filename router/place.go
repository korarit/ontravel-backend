package router

import (
	"github.com/gofiber/fiber/v2"
	"backend/modules/place"

)

// Router is a function that return fiber app
func RouterPlace(router fiber.Router) {

	// search place by keyword (GET /search?keyword=)
	router.Get("/search", place.Search)

	// recommend place (GET /recommend?limit=)
	router.Get("/recommend", place.Recommend)

	// get place by id (GET /:id)
	router.Get("/:id", place.GetPlaceById)

	// create place (POST /)
	router.Post("/", place.Created)
	
	
	// router.Put("/:id", place.Edit)
	// router.Delete("/:id", place.Delete)


}