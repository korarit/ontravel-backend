package created

import (
	// "log"
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"strconv"

	"backend/modules/hotel/entities"
	"backend/modules/hotel/repository/mongodb/created"
	"backend/modules/hotel/repository/api/cloudinary"
)

func CreatedHotel(userId string, hotel_data entities.HotelData, image_list map[string][]*multipart.FileHeader, context context.Context) (string, error) {

	//check payload
	if hotel_data.Name == "" || hotel_data.TypeHotel == nil || hotel_data.Location.Amphoe == "" || hotel_data.Location.Province == "" || 
	hotel_data.Location.District == "" || hotel_data.Location.Zipcode == "" || hotel_data.Location.Latitude == 0 || 
	hotel_data.Location.Longitude == 0 || hotel_data.Contacts == nil || len(hotel_data.Rooms) == 0 {
		return "", errors.New("payload is missing")
	}

	//check image
	if image_list == nil {
		return "", errors.New("image is missing")
	}

	var image_public []string
	for _, image := range image_list["image_files"] {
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


	var list_room []entities.RoomHotel

	//for loop rooms to upload image
	for _, room := range hotel_data.Rooms {
		RoomId := "image_room" + strconv.FormatInt(room.RoomId, 10)

		var list_image_room_public []string
		for _, image_room := range image_list[RoomId] {
			//check image type
			image_type := image_room.Header.Get("Content-Type")
			if strings.HasPrefix(image_type, "image/") {
				cloudinary_data, err := cloudinary.UploadFile(context, image_room, "hotels_room")
				if err == nil {
					list_image_room_public = append(list_image_room_public, cloudinary_data)
				}
			}
		}
		list_room = append(list_room, entities.RoomHotel{
			RoomId: room.RoomId,
			RoomName: room.RoomName,
			Scenery: room.Scenery,
			Price: room.Price,
			BedType: room.BedType,
			Size: room.Size,
			Img: list_image_room_public,
		})
	}

	if len(list_room) == 0 {
		return "", errors.New("image room is missing")
	}

	//insert data to db
	hotel_db := entities.InsertHotelDB{
		OnwerId: userId,
		HotelName: hotel_data.Name,
		HotelType: hotel_data.TypeHotel,

		HotelPoint: 0,
		HotelReviewCount: 0,
		HotelViewCount: 0,

		Description: hotel_data.Description,
		Img: image_public,
		Location: hotel_data.Location,
		Contact: hotel_data.Contacts,
		HotelService: hotel_data.Service,
		HotelFacilities: hotel_data.Facilities,
		HotelRoom: list_room,
	}


	_, err := created.InsertToDB(hotel_db)
	if err != nil {
		return "", err
	}
	

	return "created place success", nil
}