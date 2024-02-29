package entities

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type THSMSResponseData struct {
	Credit_usage     int `json:"credit_usage"`
	Remaining_credit int `json:"remaining_credit"`
}

type THSMSResponse struct {
	Success bool              `json:"success"`
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    THSMSResponseData `json:"data"`
}

type OtpDB struct {
	Id         primitive.ObjectID `bson:"_id,omitempty"`
	Type       string             `bson:"type,omitempty"`
	UseFor     string             `bson:"use_for,omitempty"` // otp, verify, reset_password , etc
	Receiver   string             `bson:"receiver,omitempty"`
	Otp        string             `bson:"otp,omitempty"`
	Code       string             `bson:"code,omitempty"`
	VerifyOTP     bool               `bson:"VerifyOTP,omitempty"`
	NowTime    int64              `bson:"now_time,omitempty"`
	ExpireTime int64              `bson:"expire_time,omitempty"`
	IPAddress  string             `bson:"ip_address,omitempty"`
}

type OtpDBFind struct {
	Receiver   string
	UseFor     string
	Otp        string
	Code       string
	ExpireTime int64
}

type OTPData struct {
	OTPCode    string
	NowTime    int64
	ExpireTime int64
}

type OTPSenderAPI struct {
	Type     string `json:"type"`
	UseFor   string `json:"use_for"` // otp, verify, reset_password , etc
	Receiver string `json:"receiver"`
}
