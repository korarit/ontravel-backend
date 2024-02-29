package logoutdb

import (
	"context"
	"errors"
	"log"
	"os"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginList struct {
	LoginToken []string `bson:"login_token"`
}

func FindUserLoginList(Id string) (LoginList, error) {

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return LoginList{}, errors.New("connect to mongodb failed")
	}

	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	objectID, err := primitive.ObjectIDFromHex(Id)
	if err != nil {
		return LoginList{}, errors.New("id is fail to convert to objectID")
	}

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")
	option := options.FindOne().SetProjection(bson.M{"login_token": 1})

	var result LoginList

	errs := coll.FindOne(context.TODO(), bson.M{"_id": objectID}, option).Decode(&result)

	if errs != nil {
		return LoginList{}, errors.New("invalid username or password")
	}

	return LoginList{LoginToken: result.LoginToken}, nil
}

func RemoveLoginToken(Id string, NewList []string) (bool, error) {

	objectID, err := primitive.ObjectIDFromHex(Id)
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

	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	var errs error
	_, errs = coll.UpdateOne(context.TODO(), bson.M{"_id": objectID}, bson.M{"$set": bson.M{"login_token": NewList}})

	if errs != nil {
		return false, errors.New("update login token failed")
	}

	return true, nil
}