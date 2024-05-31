package created

import (
	"context"
	"log"
	"os"
	"errors"

	"backend/modules/hotel/entities"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"


)


func InsertToDB(DataInsert entities.InsertHotelDB) (bool, error) {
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
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("hotels");
	newInsert := entities.HotelDB{
		OnwerId : DataInsert.OnwerId,
		HotelName : DataInsert.HotelName,
		HotelType : DataInsert.HotelType,

		HotelPoint : DataInsert.HotelPoint,
		HotelReviewCount : DataInsert.HotelReviewCount,
		HotelViewCount : DataInsert.HotelViewCount,

		HotelDescription : DataInsert.HotelDescription,
		HotelImg : DataInsert.HotelImg,
		HotelLocation : DataInsert.HotelLocation,
		HotelContact : DataInsert.HotelContact,

		HotelRoom : DataInsert.HotelRoom,
		HotelService : DataInsert.HotelService,
		HotelFacilities : DataInsert.HotelFacilities,

	}

	result, err := coll.InsertOne(context.TODO(), newInsert);
	if err != nil || result == nil{
		log.Fatal(err)
		return false, err
	};
	
	return true, nil
}