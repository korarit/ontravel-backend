package get

import (
	"backend/modules/hotel/entities"
	"backend/modules/hotel/repository/mongodb/get"

)

// GetPlaceById is a function that return 

func GetHotelById(place_id int64) (entities.HotelDB, error) {

	//get data from db
	place, err := get.GetHotelById(place_id)
	if err != nil {
		return entities.HotelDB{}, err
	}

	return place, nil
}