package userdb

import (
	"context"
	"errors"
	"log"
	"os"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpdateUserData(UserId string, key string, NewValue string) (bool, error) {

	objectID, err := primitive.ObjectIDFromHex(UserId)
	if err != nil {
		return false, errors.New("id is fail to convert to objectID")
	}

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return false, errors.New("connect to mongodb failed")
	}
	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	var errs error

	_, errs = coll.UpdateOne(context.TODO(), bson.M{"_id": objectID}, bson.M{"$set": bson.M{key: NewValue}})

	if errs != nil {
		return false, errors.New("not found user by phone or email")
	}

	return true, nil
}

func UpdateUserImgDB(UserId string, PUBLIC_ID string) (bool, error) {

	objectID, err := primitive.ObjectIDFromHex(UserId)
	if err != nil {
		return false, errors.New("id is fail to convert to objectID")
	}

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return false, errors.New("connect to mongodb failed")
	}
	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	var errs error

	_, errs = coll.UpdateOne(context.TODO(), bson.M{"_id": objectID}, bson.M{"$set": bson.M{"profile_img": PUBLIC_ID}})

	if errs != nil {
		return false, errors.New("not found user")
	}

	return true, nil
}
