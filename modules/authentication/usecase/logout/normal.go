package logout

import (
	"errors"


	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/logoutdb"

	"context"
)

func NormalUserLogout(Login_token string, Id string, Context context.Context) (entities.LogoutAPI, error) {

	//check user in database
	UserDataDB, err := logoutdb.FindUserLoginList(Id)
	if err != nil {
		return entities.LogoutAPI{}, errors.New("invalid username or password")
	}


	//remove token from list
	var result_list []string
	for _, token := range UserDataDB.LoginToken {
		err_token := entities.CheckLoginToken(Login_token, Id, token)
		if err_token != true {
			result_list = append(result_list, token)
		}
	}

	//update token list
	updateTokenList, err := logoutdb.RemoveLoginToken(Id, result_list)
	if !updateTokenList || err != nil {
		return entities.LogoutAPI{}, errors.New("remove login token failed")
	}

	return entities.LogoutAPI{Success: true}, nil
}
