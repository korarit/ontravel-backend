package entities

import (
	"mime/multipart"
)

type RegisterAPI struct {
	Username       string
	Name           string
	LastName       string
	ProfileImg     *multipart.FileHeader //Profile image url from cloudfare S3
	Province       string
	Email          string
	PhoneNumber    string
	Password       string
	Interests      []string
	OTP            string //OTP For verify
	OTPCode        string //OTP Code
	Provider       string //none , Facebook, Google, Line, etc
	ProviderAuthID string //none , Facebook ID, Google ID, Line ID, etc
};

type InsertUserDB struct {
	Username       string
	Name           string
	LastName       string
	ProfileImg     string //Profile image url from cloudfare S3
	Province       string
	Email          string
	PhoneNumber    string
	Password       string
	Interests      []string
	Provider       string
	ProviderAuthID string
	CreateTime	 string
	LoginToken []string //JWT Token List
};

type RegisterAPIResponse struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	Name	   string `json:"name"`
	LastName   string `json:"last_name"`
	ProfileImg string `json:"profile_img"` //Profile image from cloudinary (PUBLIC_ID)
};