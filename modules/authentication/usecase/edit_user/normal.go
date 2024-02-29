package edit_user

import (
	"errors"
	"log"

	"backend/modules/authentication/entities"
	"backend/modules/authentication/repository/mongodb/userdb"
	"backend/modules/authentication/repository/api/cloudinary"
	"mime/multipart"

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
func EditUserImage(UserId string, image *multipart.FileHeader, Context context.Context) (entities.UserEditImageResponse, error) {

	//URL file
	var URLFile string
	var err error
	//file upload
	if image != nil {
		var err error
		//upload file
		URLFile, err = cloudinary.UploadFile(Context, image, "profile")
		if err != nil {
			log.Fatalln(err)
			return entities.UserEditImageResponse{}, errors.New("upload file failed")
		}

	}

	if image != nil {
		if URLFile == "" {
			log.Panicln(err)
			return entities.UserEditImageResponse{}, errors.New("get file url failed")
		}
	}


	//check user in database
	UserDataDB, err := userdb.UpdateUserImgDB(UserId, URLFile)
	if err != nil || !UserDataDB{
		return entities.UserEditImageResponse{}, errors.New("can't update user data")
	}

	return entities.UserEditImageResponse{Success: true}, nil
	
}