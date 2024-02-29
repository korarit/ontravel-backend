package userdb

import (
	"context"
	"errors"
	"log"
	"os"

	"backend/modules/authentication/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func FindUserData(id string) (entities.UserDataDBreturn, error) {

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return entities.UserDataDBreturn{}, errors.New("id is fail to convert to objectID")
	}

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return entities.UserDataDBreturn{}, errors.New("connect to mongodb failed")
	}

	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	var result entities.UserDataDBreturn

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")
	option := options.FindOne().SetProjection(bson.M{
		"username": 1, 
		"name": 1, 
		"last_name": 1, 
		"profile_img": 1, 
		"phone_number": 1, 
		"email": 1, 
		"province": 1, 
		"interests": 1,
		"auth_facebook": 1,
		"auth_google": 1,
		"auth_line": 1})

	errs := coll.FindOne(context.TODO(), bson.M{"_id": objectID}, option).Decode(&result)

	if errs != nil {
		return entities.UserDataDBreturn{}, errors.New("invalid id")
	}

	return result, nil
}
