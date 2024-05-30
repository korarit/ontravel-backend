package get

import (
	"backend/modules/place/entities"
	"backend/modules/place/repository/mongodb/get"

)

// RecommendPlace is a function that return list of place
func GetRecommendPlace(limit_count int64) ([]entities.PlaceDB, error) {

	//get data from db
	place_list, err := get.GetRecommend(limit_count)
	if err != nil {
		return []entities.PlaceDB{}, err
	}

	return place_list, nil

}