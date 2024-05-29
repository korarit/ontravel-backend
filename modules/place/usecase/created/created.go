package created

import (
	// "log"
	"context"
	"errors"
	"mime/multipart"
	"strings"

	"backend/modules/place/entities"
	"backend/modules/place/repository/api/cloudinary"
)

func CreatedPlace(userId string, place_data entities.PlaceData, image_list []*multipart.FileHeader, context context.Context) (string, error) {

	//check payload
	if place_data.Nmae == "" || place_data.TypePlace == nil || place_data.Location.Amphoe == "" || place_data.Location.Province == "" || 
	place_data.Location.District == "" || place_data.Location.Zipcode == "" || place_data.Location.Latitude == 0 || 
	place_data.Location.Longitude == 0 || place_data.Contacts == nil {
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
			cloudinary_data, err := cloudinary.UploadFile(context, image, "place")
			if err == nil {
				image_public = append(image_public, cloudinary_data)
			}
		}
	}

	if len(image_public) == 0 {
		return "", errors.New("image is missing")
	}

	

	return "created place success", nil
}