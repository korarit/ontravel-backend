package get

import (
	"backend/modules/hotel/entities"
	"backend/modules/hotel/repository/mongodb/get"
	"errors"
)

// SearchPlace is a function to search place
func SearchHotel(search string) ([]entities.HotelDB, error) {
	
	if search == "" {
		return []entities.HotelDB{}, nil
	}
	
	places, err := get.SearchPlace(search)
	if err != nil {
		return []entities.HotelDB{}, err
	}

	if len(places) == 0 {
		return []entities.HotelDB{}, errors.New("not found place with keyword")
	}

	return places, nil
}