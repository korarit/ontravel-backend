package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

)

type InsertHotelDB struct {
	OnwerId					string
	HotelName				string
	HotelType				[]string

	HotelPoint				int64
	HotelReviewCount		int64
	HotelViewCount			int64

	HotelDescription		string
	HotelImg				[]string
	HotelLocation			LocationHotel
	HotelContact			[]ContactsHotel

	HotelService			[]string
	HotelFacilities			[]string

	HotelRoom				[]RoomHotel

}

type RoomHotel struct {
	RoomId					int64
	RoomName				string
	Scenery					string
	Price					float64
	Img						[]string
	BedType					string
	Size					string
}	

type HotelDB struct {
	Id						primitive.ObjectID		`bson:"_id,omitempty"`
	HotelId					int64					`bson:"hotel_id,omitempty"`
	OnwerId					string					`bson:"owner_id"`
	HotelName				string 					`bson:"name,omitempty"`
	HotelType				[]string 				`bson:"type,omitempty"`

	HotelPoint				int64					`bson:"point"`
	HotelReviewCount		int64					`bson:"review_count"`
	HotelViewCount			int64					`bson:"view_count"`

	HotelDescription		string					`bson:"description,omitempty"`
	HotelImg				[]string				`bson:"img,omitempty"`
	HotelLocation			LocationHotel			`bson:"location,omitempty"`
	HotelContact			[]ContactsHotel			`bson:"contact,omitempty"`

	HotelService			[]string				`bson:"service,omitempty"`
	HotelFacilities			[]string				`bson:"facilities,omitempty"`


	HotelRoom				[]RoomHotel				`bson:"list_room,omitempty"`


	SeacrhScoreNLP			float64					`bson:"SeacrhScoreNLP,omitempty"`
}