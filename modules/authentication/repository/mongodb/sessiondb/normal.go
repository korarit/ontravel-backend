package sessiondb

import (
	"context"
	"errors"
	"log"
	"os"

	"backend/modules/authentication/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson/primitive"
)



func FindUserSession(id string) (entities.LoginDBReturn, error) {

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return entities.LoginDBReturn{}, errors.New("id is fail to convert to objectID")
	}

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return entities.LoginDBReturn{}, errors.New("connect to mongodb failed")
	}

	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	var result entities.LoginDB

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")
	option := options.FindOne().SetProjection(bson.M{"name": 1, "last_name": 1, "password": 1, "profile_img": 1, "phone_number": 1, "login_token": 1})

	errs := coll.FindOne(context.TODO(), bson.M{"_id": objectID}, option).Decode(&result)

	if errs != nil {
		return entities.LoginDBReturn{}, errors.New("invalid id")
	}

	return entities.LoginDBReturn{Name: result.Name, LastName: result.LastName, ProfileImg: result.ProfileImg, LoginToken: result.LoginToken}, nil
}