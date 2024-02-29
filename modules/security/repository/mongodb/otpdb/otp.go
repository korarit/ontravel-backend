package otpdb

import (
	"context"
	"log"
	"os"
	"errors"

	"backend/modules/security/entities"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"


  )
func InsertToDB(tpye string, receiver string, UseFor string, otp string, code string, NowTime int64 , ExpireTime int64,  IPAddress string) (bool, error) {

	if tpye == "" || receiver == "" || otp == "" || code == "" || ExpireTime == 0 || IPAddress == "" {
		return false, errors.New("payload is missing")
	}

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
	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("otp");
	newInsert := entities.OtpDB{
		Type : tpye, 
		Receiver : receiver, 
		UseFor: UseFor, 
		Otp : otp, 
		Code : code,  
		VerifyOTP: false, 
		NowTime : NowTime, 
		ExpireTime : ExpireTime, 
		IPAddress : IPAddress};

	result, err := coll.InsertOne(context.TODO(), newInsert);
	if err != nil || result == nil{
		//log.Fatal(err)
		return false, err
	};
	
	return true, nil
}

func UpdateVerify(code string) (bool) {
	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return false
	}
	defer func() {
	  if err = client.Disconnect(context.TODO()); err != nil {
		log.Fatal(err)
	  }
	}()
	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("otp")

	_, err = coll.UpdateOne(context.Background(), bson.M{"code": code}, bson.M{"$set": bson.M{"VerifyOTP": true}})
	if err != nil {
		//log.Fatal(err)
		return false
	}
	
	return true
}

func CheckNotCode(code string) (bool, error){
	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return false, err
	}
	defer func() {
	  if err = client.Disconnect(context.TODO()); err != nil {
		log.Fatal(err)
	  }
	}()
	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("otp")
	var result entities.OtpDB

	err = coll.FindOne(context.Background(), bson.M{"code": code}).Decode(&result)
	if err != nil {
		//log.Fatal(err)
		return false, err
	}
	
	//log.Println("Pinged your deployment. You successfully connected to MongoDB!")

	return true, nil

}

func FindOtpByCode(code string) (bool, entities.OtpDBFind, error) {
	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(os.Getenv("MONGODB_URI")).SetServerAPIOptions(serverAPI)
	// Create a new client and connect to the server
	client, err := mongo.Connect(context.TODO(),opts)
	if err != nil {
		log.Fatal(err)
		return false, entities.OtpDBFind{}, err
	}
	defer func() {
	  if err = client.Disconnect(context.TODO()); err != nil {
		log.Fatal(err)
	  }
	}()
	// insertData if confirm a successful connection
	coll := client.Database(os.Getenv("MONGODB_DB_NAME")).Collection("otp")

	var result entities.OtpDB

	err = coll.FindOne(context.Background(), bson.M{"code": code}).Decode(&result)
	if err != nil {
		//log.Fatal(err)
		return false, entities.OtpDBFind{}, err
	}
	
	//log.Println("Pinged your deployment. You successfully connected to MongoDB!")
	dataReturn := entities.OtpDBFind{
		Receiver : result.Receiver, 
		UseFor : result.UseFor, 
		Code : result.Code, 
		Otp: result.Otp, 
		ExpireTime : result.ExpireTime}

	//return เฉพาะ id, code, otp
	return true, dataReturn, nil
}