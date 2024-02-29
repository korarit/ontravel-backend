package register

import (
	"errors"
	"log"

	"time"

	"backend/modules/authentication/entities"
	//"backend/modules/authentication/repository/api/cloudflare"
	"backend/modules/authentication/repository/api/cloudinary"
	"backend/modules/authentication/repository/mongodb/registerdb"
	"backend/modules/security/usecase/otp"

	"context"
	"golang.org/x/crypto/bcrypt"
)


func NormalUserRegister(UserData entities.RegisterAPI, Context context.Context) (entities.RegisterAPIResponse, error) {
	//Check payload
	if UserData.Username == "" || UserData.Password == "" || UserData.PhoneNumber == "" || UserData.OTP == "" || UserData.OTPCode == "" {
		return entities.RegisterAPIResponse{}, errors.New("payload is missing")
	}

	//Check OTP
	OTPData, err := otp.VerifySMS(UserData.OTP, UserData.OTPCode, UserData.PhoneNumber, "register")
	if err != nil || !OTPData {
		return entities.RegisterAPIResponse{}, errors.New("otp is missing")
	}

	//encrypt password
	PasswordHash, err := bcrypt.GenerateFromPassword([]byte(UserData.Password), 14)
	if err != nil {
		return entities.RegisterAPIResponse{}, errors.New("encrypt password failed")
	}

	//URL file
	var URLFile string
	//file upload
	if UserData.ProfileImg != nil {
		var err error
		//upload file
		URLFile, err = cloudinary.UploadFile(Context, UserData.ProfileImg, "profile")
		if err != nil {
			log.Fatalln(err)
			return entities.RegisterAPIResponse{}, errors.New("upload file failed")
		}

	}

	if UserData.ProfileImg != nil {
		if URLFile == "" {
			log.Panicln(err)
			return entities.RegisterAPIResponse{}, errors.New("get file url failed")
		}
	}

	//create time
	loc, _err := time.LoadLocation("Asia/Bangkok")
	if _err != nil {
		return entities.RegisterAPIResponse{}, errors.New("create time failed")
	}
	timeNow := time.Now().In(loc).String()

	var ListLoginToken []string

	//insert to db
	DataInsert := entities.InsertUserDB{
		Username:       UserData.Username,
		Name:           UserData.Name,
		LastName:       UserData.LastName,
		ProfileImg:     URLFile,
		Province:       UserData.Province,
		Email:          UserData.Email,
		PhoneNumber:    UserData.PhoneNumber,
		Password:       string(PasswordHash),
		Interests:      UserData.Interests,
		Provider:       "",
		ProviderAuthID: "",
		CreateTime:     timeNow,
		LoginToken:     ListLoginToken}

	InsertResult, err := registerdb.InsertToDB(DataInsert)
	if err != nil || !InsertResult {
		return entities.RegisterAPIResponse{}, errors.New("insert to db failed")
	}

	return entities.RegisterAPIResponse{Success: true, Message: "Register Sucuess", Name: UserData.Username, LastName: UserData.LastName, ProfileImg: URLFile}, nil
}
