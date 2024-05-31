package get

import (
	"backend/modules/hotel/entities"
	"backend/modules/hotel/repository/mongodb/get"

)

// RecommendPlace is a function that return list of place
func GetRecommendHotel(limit_count int64) ([]entities.HotelDB, error) {

	//get data from db
	hotel_list, err := get.GetRecommend(limit_count)
	if err != nil {
		return []entities.HotelDB{}, err
	}

	return hotel_list, nil

}