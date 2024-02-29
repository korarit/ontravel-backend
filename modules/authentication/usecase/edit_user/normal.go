package edit_user

import (
	"errors"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/userdb"

	"context"
)

func EditUserData(UserId string, Key string, NewValue string, Context context.Context) (entities.UserEditResponse, error) {

	//check user in database
	UserDataDB, err := userdb.UpdateUserData(UserId, Key, NewValue)
	if err != nil || !UserDataDB{
		return entities.UserEditResponse{}, errors.New("can't update user data")
	}

	return entities.UserEditResponse{Success: true}, nil
	
}
