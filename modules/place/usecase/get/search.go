package get

import (
	"backend/modules/place/entities"
	"backend/modules/place/repository/mongodb/get"
	"errors"
)

// SearchPlace is a function to search place
func SearchPlace(search string) ([]entities.PlaceDB, error) {
	
	if search == "" {
		return []entities.PlaceDB{}, nil
	}
	
	places, err := get.SearchPlace(search)
	if err != nil {
		return []entities.PlaceDB{}, err
	}

	if len(places) == 0 {
		return []entities.PlaceDB{}, errors.New("not found place with keyword")
	}

	return places, nil
}