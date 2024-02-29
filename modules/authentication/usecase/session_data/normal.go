package session_data

import (
	"errors"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/sessiondb"

	"context"
)

func NormalUserSession(JWTToken string,Id string, Context context.Context) (entities.LoginAPIResponse, error) {

	//check user in database
	UserDataDB, err := sessiondb.FindUserSession(Id)
	if err != nil {
		return entities.LoginAPIResponse{}, errors.New("invalid username or password")
	}

	return entities.LoginAPIResponse{Success: true, Message: "Login Sucuess", Name: UserDataDB.Name, LastName: UserDataDB.LastName, ProfileImg: UserDataDB.ProfileImg, JWTLoginToken: JWTToken}, nil
	
}
