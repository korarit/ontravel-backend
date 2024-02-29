package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NormalUserDB struct {
	Id           primitive.ObjectID   `bson:"_id,omitempty"`
	Username     string               `bson:"username,omitempty"`
	AuthFacebook string               `bson:"auth_facebook,omitempty"` //Facebook ID for login hash with bcrypt
	AuthGoogle   string               `bson:"auth_google,omitempty"`   //Google ID for login hash with bcrypt
	AuthLine     string               `bson:"auth_line,omitempty"`  //Line ID for login hash with bcrypt
	Name         string               `bson:"name,omitempty"`          //First name
	LastName     string               `bson:"last_name,omitempty"`     //Last name
	ProfileImg   string               `bson:"profile_img,omitempty"`   //Profile image url from cloudfare S3
	Province     string               `bson:"province,omitempty"`
	Email        string               `bson:"email,omitempty"`
	PhoneNumber  string               `bson:"phone_number,omitempty"`	//Phone number ++66
	Password     string               `bson:"password,omitempty"` //Password hash with bcrypt
	TwoFactorSMS    bool               `bson:"two_factor_sms,omitempty"` //Two factor authentication with SMS
	TwoFactorEmail  bool               `bson:"two_factor_email,omitempty"` //Two factor authentication with Email
	Interests    []string             `bson:"interests,omitempty"` //Interest list
	PlanList     []primitive.ObjectID `bson:"plan_list,omitempty"` //ID of plan
	AdminPlace   []primitive.ObjectID `bson:"list_admin,omitempty"` //ID of admin place
	LoginTime   string               `bson:"login_time,omitempty"` //Last login time
	CreateTime   string               `bson:"create_time,omitempty"` //Create time
	LoginToken   []string             `bson:"login_token,omitempty"` //Bcrypt hash of login token
}

type UserDataDBreturn struct {
	Username    string `bson:"username"`
	Name        string `bson:"name"`
	LastName    string `bson:"last_name"`
	ProfileImg  string `bson:"profile_img"`
	Province    string `bson:"province"`
	Email       string `bson:"email"`
	PhoneNumber string `bson:"phone_number"`
	Interests   []string `bson:"interests"`
	AuthFB string `bson:"auth_facebook"`
	AuthGoogle string `bson:"auth_google"`
	AuthLine string `bson:"auth_line"`
}

type UserDataResposne struct {
	Success  	bool   `json:"success"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	LastName    string `json:"last_name"`
	ProfileImg  string `json:"profile_img"`
	Province    string `json:"province"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	Interests   []string `json:"interests"`
	StatusAuthFB bool `json:"status_auth_fb"`
	StatusAuthGoogle bool `json:"status_auth_google"`
	StatusAuthLine bool `json:"status_auth_line"`
}

type UserEditResponse struct {
	Success  	bool   `json:"success"`
}

type UserEditImageResponse struct{
	Success  	bool   `json:"success"`
	ProfileImg  string `json:"profile_img"`
}