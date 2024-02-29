package forget

import (
	"errors"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/forgetdb"

	"context"
	"golang.org/x/crypto/bcrypt"
)


type ChangePassword struct {
	Success bool `json:"success"`
}

func ForgetPassword_User(payload entities.ForgetAPI, Context context.Context) (ChangePassword, error) {

	//check user in database
	CheckHave, err := forgetdb.FindUserByPhone_Email(payload.Type, payload.Username)
	if !CheckHave|| err != nil {
		return ChangePassword{}, errors.New("not found user")
	}

	//encrypt password
	PasswordHash, err := bcrypt.GenerateFromPassword([]byte(payload.NewPassword), 14)
	if err != nil {
		return ChangePassword{}, errors.New("encrypt password failed")
	}
	//update password
	updatePassword, err := forgetdb.UpdatePassword(payload.Type, payload.Username, string(PasswordHash))
	if !updatePassword || err != nil {
		return ChangePassword{}, errors.New("update password failed")
	}

	return ChangePassword{Success: true}, nil
	
}

type HaveUser struct {
	Success bool
}

func CheckHaveUser(payload entities.HaveUserRequest, Context context.Context) (HaveUser, error) {

	//check user in database
	CheckHave, err := forgetdb.FindUserByPhone_Email(payload.Type, payload.Username)
	if !CheckHave || err != nil {
		return HaveUser{}, errors.New("not found user")
	}

	return HaveUser{Success: true}, nil
	
}