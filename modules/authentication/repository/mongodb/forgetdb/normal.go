package forgetdb

import (
	"context"
	"errors"
	"log"
	"os"

	"backend/modules/authentication/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func FindUserByPhone_Email(Type string, username string) (bool, error) {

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

	var result entities.LoginDB

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")
	option := options.FindOne().SetProjection(bson.M{"name": 1})

	var errs error

	if Type == "phone" {
		errs = coll.FindOne(context.TODO(), bson.M{"phone_number": username}, option).Decode(&result)
	} else if Type == "email" {
		errs = coll.FindOne(context.TODO(), bson.M{"email": username}, option).Decode(&result)
	}

	if errs != nil {
		return false, errors.New("not found user by phone or email")
	}

	return true, nil
}

func UpdatePassword(Type string, username string, password string) (bool, error) {
	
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

	if Type == "phone" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"phone_number": username}, bson.M{"$set": bson.M{"password": password}})
	} else if Type == "email" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"email": username}, bson.M{"$set": bson.M{"password": password}})
	}

	if errs != nil {
		return false, errors.New("not found user by phone or email")
	}

	return true, nil
}