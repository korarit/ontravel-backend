package tokendb

import (
	"context"
	"errors"
	"log"
	"os"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"backend/modules/authentication/entities"
)


type TokenUserSession struct {
	Id primitive.ObjectID `bson:"_id"`
	LoginToken []entities.LoginToken `bson:"login_token"`
}

type ReturnData struct {
	UserId string
	LoginToken []entities.LoginToken
}


func FindUserId(Phone string) (ReturnData, error) {

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		log.Fatal(err)
		return ReturnData{}, errors.New("connect to mongodb failed")
	}

	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatal(err)
		}
	}()

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	option := options.FindOne().SetProjection(bson.M{"_id": 1, "login_token": 1})

	var result TokenUserSession

	errs := coll.FindOne(context.TODO(), bson.M{"phone_number": Phone}, option).Decode(&result)

	if errs != nil {
		return ReturnData{}, errors.New("invalid username or password")
	}

	return ReturnData{UserId: result.Id.Hex(),LoginToken: result.LoginToken}, nil
}