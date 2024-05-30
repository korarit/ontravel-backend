package router

import (
	"github.com/gofiber/fiber/v2"
	"backend/modules/place"

)

// Router is a function that return fiber app
func RouterPlace(router fiber.Router) {
	router.Get("/search", place.Search)
	router.Get("/recommend", place.Recommend)
	// router.Get("/:id", place.GetById)

	router.Post("/", place.Created)
	
	
	// router.Put("/:id", place.Edit)
	// router.Delete("/:id", place.Delete)


}