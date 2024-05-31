package created

import (
	"context"
	"log"
	"os"
	"errors"

	"backend/modules/place/entities"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"


)


func InsertToDB(DataInsert entities.InsertPlaceDB) (bool, error) {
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


	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("places");
	newInsert := entities.PlaceDB{
		OnwerId : DataInsert.OnwerId,
		PlaceName : DataInsert.PlaceName,
		PlaceType : DataInsert.PlaceType,
		PlacePoint : DataInsert.PlacePoint,
		PlaceReviewCount : DataInsert.PlaceReviewCount,
		PlaceViewCount : DataInsert.PlaceViewCount,
		PlaceDescription : DataInsert.PlaceDescription,
		PlaceImg : DataInsert.PlaceImg,
		PlaceLocation : DataInsert.PlaceLocation,
		PlaceContact : DataInsert.PlaceContact,

	}

	result, err := coll.InsertOne(context.TODO(), newInsert);
	if err != nil || result == nil{
		log.Fatal(err)
		return false, err
	};
	
	return true, nil
}