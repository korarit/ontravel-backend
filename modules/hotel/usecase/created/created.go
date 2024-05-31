package created

import (
	// "log"
	"context"
	"errors"
	"mime/multipart"
	"strings"

	"backend/modules/hotel/entities"
	"backend/modules/hotel/repository/mongodb/created"
	"backend/modules/hotel/repository/api/cloudinary"
)

func CreatedHotel(userId string, hotel_data entities.HotelData, image_list []*multipart.FileHeader, context context.Context) (string, error) {

	//check payload
	if hotel_data.Name == "" || hotel_data.TypePlace == nil || hotel_data.Location.Amphoe == "" || hotel_data.Location.Province == "" || 
	hotel_data.Location.District == "" || hotel_data.Location.Zipcode == "" || hotel_data.Location.Latitude == 0 || 
	hotel_data.Location.Longitude == 0 || hotel_data.Contacts == nil {
		return "", errors.New("payload is missing")
	}

	//check image
	if image_list == nil {
		return "", errors.New("image is missing")
	}

	var image_public []string
	for _, image := range image_list {
		//check image type
		image_type := image.Header.Get("Content-Type")
		if strings.HasPrefix(image_type, "image/") {
			cloudinary_data, err := cloudinary.UploadFile(context, image, "hotels")
			if err == nil {
				image_public = append(image_public, cloudinary_data)
			}
		}
	}

	if len(image_public) == 0 {
		return "", errors.New("image is missing")
	}

	//insert data to db
	hotel_db := entities.InsertHotelDB{
		OnwerId: userId,
		HotelName: hotel_data.Name,
		HotelType: hotel_data.TypePlace,

		HotelPoint: 0,
		HotelReviewCount: 0,
		HotelViewCount: 0,

		HotelDescription: hotel_data.Description,
		HotelImg: image_public,
		HotelLocation: hotel_data.Location,
		HotelContact: hotel_data.Contacts,

		HotelService: hotel_data.Service,
		HotelFacilities: hotel_data.Facilities,
		HotelRoom: hotel_data.Rooms,
	}

	_, err := created.InsertToDB(hotel_db)
	if err != nil {
		return "", err
	}
	

	return "created place success", nil
}