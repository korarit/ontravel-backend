package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

)

type PlaceDB struct {
	Id						primitive.ObjectID		`bson:"_id,omitempty"`
	PlaceName				string 					`bson:"name,omitempty"`
	PlaceType				[]string 				`bson:"type,omitempty"`

	PlacePoint				int						`bson:"point,omitempty"`
	PlaceReviewCount		int						`bson:"review_count,omitempty"`
	PlaceViewCount			int						`bson:"view_count,omitempty"`

	PlaceDescription		string					`bson:"description,omitempty"`
	PlaceImg				[]string				`bson:"img,omitempty"`
	PlaceLocation			LocationPlace			`bson:"location,omitempty"`
	PlaceContact			[]ContactsPlace			`bson:"contact,omitempty"`

}