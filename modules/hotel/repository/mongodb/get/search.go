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

func SearchPlace(search string) ([]entities.HotelDB, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)

	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return []entities.HotelDB{}, errors.New("connect to mongodb failed")
	}

	// set keyword for search to optimize search result with wildcard before and after keyword
	optimize_keyword := "*" + search + "*"

	pipeline := mongo.Pipeline{
		{{Key: "$search", Value: bson.D{
			{Key: "index", Value: "search_hotels"},
			{Key: "text", Value: bson.D{
				{Key: "path", Value: "name"},
				{Key: "query", Value: optimize_keyword},
			}},
			{Key: "scoreDetails", Value: true},
		}}},
		{{Key: "$project", Value: bson.D{
			{Key: "SeacrhScoreNLP", Value: bson.D{ {Key: "$meta", Value: "searchScore"} }},
			{Key: "name", Value: 1},
			{Key: "img", Value: 1},
			{Key: "hotel_id", Value: 1},
		}}},
		{{Key: "$sort", Value: bson.D{
			{Key: "SeacrhScoreNLP", Value: -1},
		}}},
	}

	// Create a new client and connect to the server
	cursor, err := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("hotels").Aggregate(context.Background(), pipeline);
	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(context.Background())

	// อ่านข้อมูลที่ได้จาก cursor
	var results []entities.HotelDB

	if err = cursor.All(context.TODO(), &results); err != nil {
		log.Fatal(err)
		return []entities.HotelDB{}, errors.New("invalid id search")
	}

	if len(results) == 0 {
		return []entities.HotelDB{}, nil
	}

	return results, nil


}