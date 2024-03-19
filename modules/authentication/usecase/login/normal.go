package login

import (
	"errors"
	"time"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/logindb"

	"context"
)

func NormalUserLogin(UserData entities.LoginAPI, Context context.Context) (entities.LoginAPIResponse, error) {
	//Check payload
	if UserData.Type == "" || UserData.Username == "" || UserData.Password == ""{
		return entities.LoginAPIResponse{}, errors.New("payload is missing")
	}

	//check user in database
	UserDataDB, err := logindb.FindUser(UserData.Type, UserData.Username, UserData.Password)

	if err != nil {
		return entities.LoginAPIResponse{}, errors.New("invalid username or password")
	}

	//Generate Login Token
	var HashLoginToken string
	var LoginToken string
	var errs error
	LoginToken, HashLoginToken, errs = entities.GenerateLoginToken(UserDataDB.UserId)

	if errs != nil {
		return entities.LoginAPIResponse{}, errors.New("generate login token failed")
	}

	//เอา list Logintoken 4 ตัวล่าสุด
	var ListLoginToken []entities.LoginToken
	if len(UserDataDB.LoginToken) > 4 {
		ListLoginToken = UserDataDB.LoginToken[len(UserDataDB.LoginToken)-4:]
	} else {
		ListLoginToken = UserDataDB.LoginToken
	}

	//set timezone Asia/Bangkok
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return entities.LoginAPIResponse{}, errors.New("load location failed")
	}

	//get timestamp millisecond
	nowMilisec := time.Now().In(loc).UnixMilli()



	addTokenDB, err := logindb.AddLoginToken(UserData.Type, UserData.Username, ListLoginToken, HashLoginToken, nowMilisec)
	if  !addTokenDB || err != nil {
		return entities.LoginAPIResponse{}, errors.New("add login token failed")
	}

	//timestamp
	nowtime := time.Now().In(loc).String()

	UpdateLoginTime, err := logindb.UpdateLoginTime(UserData.Type, UserData.Username, nowtime)
	if  !UpdateLoginTime || err != nil {
		return entities.LoginAPIResponse{}, errors.New("update login time failed")
	}

	//JWT Token
	
	tokenString, err := entities.EncodeJWT(UserDataDB.PhoneNumber, LoginToken, nowMilisec)
	if err != nil {
		return entities.LoginAPIResponse{}, err
	}

	//log.Println("Login Sucuess")
	return entities.LoginAPIResponse{Success: true, Message: "Login Sucuess", Name: UserDataDB.Name, LastName: UserDataDB.LastName, ProfileImg: UserDataDB.ProfileImg, JWTLoginToken: tokenString}, nil
}
