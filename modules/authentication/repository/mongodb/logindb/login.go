package logindb

import (
	"context"
	"errors"
	"log"
	"os"

	"backend/modules/authentication/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func FindUser(UsernameType string, Username string, Password string) (entities.LoginDBReturn, error) {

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

	// findOne by username
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	option := options.FindOne().SetProjection(bson.M{"name": 1, "last_name": 1, "password": 1, "profile_img": 1, "phone_number": 1, "login_token": 1})

	var result entities.LoginDB
	var errs error

	if UsernameType == "phone" {
		errs = coll.FindOne(context.TODO(), bson.M{"phone_number": Username}, option).Decode(&result)
	} else if UsernameType == "email" {
		errs = coll.FindOne(context.TODO(), bson.M{"email": Username}, option).Decode(&result)
	}

	if errs != nil {
		return entities.LoginDBReturn{}, errors.New("invalid username or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(result.Password), []byte(Password))
	if err != nil {
		return entities.LoginDBReturn{}, errors.New("invalid username or password")
	}

	return entities.LoginDBReturn{UserId: result.UserId.Hex(), PhoneNumber: result.PhoneNumber, Name: result.Name, LastName: result.LastName, ProfileImg: result.ProfileImg, LoginToken: result.LoginToken}, nil
}

func UpdateLoginTime(UsernameType string, Username string, TimeStamp string) (bool, error) {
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

	//add new token to list
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")
	var errs error

	if UsernameType == "phone" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"phone_number": Username}, bson.M{"$set": bson.M{"login_time": TimeStamp}})
	} else if UsernameType == "email" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"email": Username}, bson.M{"$set": bson.M{"login_time": TimeStamp}})
	}

	if errs != nil {
		return false, errors.New("update login time failed")
	}

	return true, nil
}


func AddLoginToken(UsernameType string, Username string, LoginTokenList []entities.LoginToken , Token string, timestamp int64) (bool, error) {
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

	//add new token to list
	NewLoginTokenList := append(LoginTokenList, entities.LoginToken{Token: Token, Timestamp: timestamp})
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("users")

	var errs error

	if UsernameType == "phone" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"phone_number": Username}, bson.M{"$set": bson.M{"login_token": NewLoginTokenList}})
	} else if UsernameType == "email" {
		_, errs = coll.UpdateOne(context.TODO(), bson.M{"email": Username}, bson.M{"$set": bson.M{"login_token": NewLoginTokenList}})
	}

	if errs != nil {
		return false, errors.New("update login token failed")
	}

	return true, nil
}