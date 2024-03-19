package entities

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	//"os"
)

type JWTLoginData struct {
	Phone       string 	`json:"username"`
	Login_token string 	`json:"login_token"`
	Timestamp	float64 	`json:"timestamp"`
}

type SessionData struct {
	Phone       string   `bson:"username"`
	Login_token []string `bson:"login_token"`
}

func EncodeJWT(PhoneNumber string, LoginToken string, timestamp int64) (string, error) {
	//timestamp
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return "", errors.New("load location failed")
	}
	//JWT Token
	clamis := jwt.MapClaims{
		"phone":       PhoneNumber,
		"login_token": LoginToken,
		"timestamp":        timestamp,
		"exp":         time.Now().In(loc).UnixNano(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, clamis)
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", errors.New("generate jwt token failed")
	}
	return tokenString, nil
}

func DecodeJWT(token string) (JWTLoginData, error) {
	//decode token
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
	if err != nil {
		return JWTLoginData{}, err
	}
	return JWTLoginData{Phone: claims["phone"].(string), Login_token: claims["login_token"].(string), Timestamp: claims["timestamp"].(float64)}, nil
}
