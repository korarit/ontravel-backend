package token_data
import (
	"errors"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/tokendb"

	"context"

)

func CheckToken(JWTToken string, Context context.Context) (string, error) {
	//Check payload
	if JWTToken == ""{
		return "", errors.New("payload is missing")
	}
	var jwt_data entities.JWTLoginData

	//decode token
	jwt_data, err := entities.DecodeJWT(JWTToken)
	if err != nil {
		return "", errors.New("invalid jwt token")
	}

	//check user in database
	UserDataDB, err := tokendb.FindUserId(jwt_data.Phone)
	if err != nil {
		return "", errors.New("invalid username or password")
	}
	//check token is in list
	var isTokenInList bool
	var isTimestampInList bool
	for _, token := range UserDataDB.LoginToken {
		if float64(token.Timestamp) == jwt_data.Timestamp {
			err_token := entities.CheckLoginToken(jwt_data.Login_token, UserDataDB.UserId, token.Token)
			if err_token == true {
				isTokenInList = true
			}
			isTimestampInList = true
			break
		}
	}



	if isTokenInList && isTimestampInList {
		return UserDataDB.UserId, nil
	} else {
		return "", errors.New("invalid username or password")
	}
}
