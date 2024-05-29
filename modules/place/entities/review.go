package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PlaceReview struct {
	Id 				primitive.ObjectID 		`bson:"_id,omitempty"`
	PlaceId 		primitive.ObjectID 		`json:"place_id"`
	UserId 			primitive.ObjectID 		`json:"user_id"`
	ReviewPoint 	float64 				`json:"review_point"`
	ReviewComment 	string 					`json:"review_comment"`
	ReviewImg 		[]string 				`json:"review_img"`
}