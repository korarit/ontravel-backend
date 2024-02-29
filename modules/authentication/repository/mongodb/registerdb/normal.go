package registerdb

import (
	"context"
	"log"
	"os"
	"errors"

	"backend/modules/authentication/entities"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"


)
func InsertToDB(DataInsert entities.InsertUserDB) (bool, error) {

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return false, errors.New("connect to mongodb failed")
	}

	defer func() {
	  if err = client.Disconnect(context.TODO()); err != nil {
		log.Fatal(err)
	  }
	}()

	//Provider set
	ProviderFB := "none"
	ProviderGoogle := "none"
	ProviderLine := "none"
	if DataInsert.Provider == "facebook" {
		ProviderFB = DataInsert.ProviderAuthID
	} else if DataInsert.Provider == "google" {
		ProviderGoogle = DataInsert.ProviderAuthID
	} else if DataInsert.Provider == "line" {
		ProviderLine = DataInsert.ProviderAuthID
	}


	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users");
	newInsert := entities.NormalUserDB{
		Username : DataInsert.Username,
		Name : DataInsert.Name,
		LastName : DataInsert.LastName,
		ProfileImg : DataInsert.ProfileImg,
		Province : DataInsert.Province,
		Email : DataInsert.Email,
		PhoneNumber : DataInsert.PhoneNumber,
		Password : DataInsert.Password,
		Interests : DataInsert.Interests,
		AuthFacebook: ProviderFB,
		AuthGoogle: ProviderGoogle,
		AuthLine: ProviderLine,
		CreateTime: DataInsert.CreateTime,
		LoginToken: DataInsert.LoginToken,
		TwoFactorSMS: false,
		TwoFactorEmail: false};

	result, err := coll.InsertOne(context.TODO(), newInsert);
	if err != nil || result == nil{
		log.Fatal(err)
		return false, err
	};
	
	return true, nil
}
