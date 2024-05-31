package get

import (
	"context"
	"log"
	"os"
	"errors"

	"backend/modules/hotel/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetHotelById (place_id int64) (entities.HotelDB, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)

	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return entities.HotelDB{}, errors.New("connect to mongodb failed")
	}

	var result entities.HotelDB

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("hotels")
	option := options.FindOne().SetProjection(bson.M{
		"name": 1, 
		"type": 1, 
		"point": 1, 
		"review_count": 1, 
		"view_count": 1, 
		"description": 1, 
		"img": 1,
		"location": 1,
		"contact": 1,
		"hotel_id": 1,
		"list_room": 1,
		"service": 1,
		"facilities": 1,
	})

	errs := coll.FindOne(context.TODO(), bson.M{"hotel_id": place_id}, option).Decode(&result)

	if errs != nil {
		return entities.HotelDB{}, errors.New("invalid id")
	}

	return result, nil
}