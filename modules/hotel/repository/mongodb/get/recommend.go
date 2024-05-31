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


func GetRecommend(limit_count int64) ([]entities.HotelDB, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)

	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return []entities.HotelDB{}, errors.New("connect to mongodb failed")
	}


	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
		  log.Fatal(err)
		}
	}()


	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("hotels");
	findoption := options.Find().SetSort(bson.D{{Key: "view_count", Value: -1},{Key: "point", Value: -1}}).SetLimit(limit_count)


	cursor, errs := coll.Find(context.TODO(), bson.D{}, findoption)

	if errs != nil {
		return []entities.HotelDB{}, errors.New("invalid id")
	}

	// อ่านข้อมูลที่ได้จาก cursor
    var results []entities.HotelDB
    if err = cursor.All(context.TODO(), &results); err != nil {
        log.Fatal(err)
    }
	
	return results, nil
}