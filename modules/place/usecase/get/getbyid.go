package get

import (
	"backend/modules/place/entities"
	"backend/modules/place/repository/mongodb/get"

)

// GetPlaceById is a function that return 

func GetPlaceById(place_id int64) (entities.PlaceDB, error) {

	//get data from db
	place, err := get.GetPlaceById(place_id)
	if err != nil {
		return entities.PlaceDB{}, err
	}

	return place, nil
}