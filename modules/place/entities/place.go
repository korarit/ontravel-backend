package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

)

type InsertPlaceDB struct {
	OnwerId					string
	PlaceName				string
	PlaceType				[]string

	PlacePoint				int64
	PlaceReviewCount		int64
	PlaceViewCount			int64

	PlaceDescription		string
	PlaceImg				[]string
	PlaceLocation			LocationPlace
	PlaceContact			[]ContactsPlace

}

type PlaceDB struct {
	Id						primitive.ObjectID		`bson:"_id,omitempty"`
	PlaceId					int64					`bson:"place_id,omitempty"`
	OnwerId					string					`bson:"owner_id,omitempty"`
	PlaceName				string 					`bson:"name,omitempty"`
	PlaceType				[]string 				`bson:"type,omitempty"`

	SeacrhScoreNLP			float64					`bson:"SeacrhScoreNLP,omitempty"`

	PlacePoint				int64					`bson:"point"`
	PlaceReviewCount		int64					`bson:"review_count"`
	PlaceViewCount			int64					`bson:"view_count"`

	PlaceDescription		string					`bson:"description,omitempty"`
	PlaceImg				[]string				`bson:"img,omitempty"`
	PlaceLocation			LocationPlace			`bson:"location,omitempty"`
	PlaceContact			[]ContactsPlace			`bson:"contact,omitempty"`

}