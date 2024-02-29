package user_data

import (
	"errors"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/userdb"

	"context"
)

func GetUserData(Id string, Context context.Context) (entities.UserDataResposne, error) {

	//check user in database
	UserDataDB, err := userdb.FindUserData(Id)
	if err != nil {
		return entities.UserDataResposne{}, errors.New("invalid username or password")
	}

	//check auth status
	var StatusAuthFB bool
	if UserDataDB.AuthFB != "none" {
		StatusAuthFB = true
	}
	var StatusAuthGoogle bool
	if UserDataDB.AuthGoogle != "none" {
		StatusAuthGoogle = true
	}
	var StatusAuthLine bool
	if UserDataDB.AuthLine != "none" {
		StatusAuthLine = true
	}


	return entities.UserDataResposne{
		Success: true, 
		Username: UserDataDB.Username,
		Name: UserDataDB.Name, 
		LastName: UserDataDB.LastName, 
		ProfileImg: UserDataDB.ProfileImg,
		Email: UserDataDB.Email,
		PhoneNumber: UserDataDB.PhoneNumber,
		Province: UserDataDB.Province,
		Interests: UserDataDB.Interests,
		StatusAuthFB: StatusAuthFB,
		StatusAuthGoogle: StatusAuthGoogle,
		StatusAuthLine: StatusAuthLine}, nil
	
}
