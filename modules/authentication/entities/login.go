package entities

import (
	"crypto/sha256"
	"encoding/hex"
	"os"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginAPI struct {
	Type     string `json:"type"`     //email or phone
	Username string `json:"username"` //email or phone number
	Password string `json:"password"`
}

type LoginToken struct {
	Token string `json:"token"`
	Timestamp  int64  `json:"timestamp"`
}

type LoginDB struct {
	UserId      primitive.ObjectID `bson:"_id"` //user id
	Name        string             `bson:"name"`
	LastName    string             `bson:"last_name"`
	Password    string             `bson:"password"`
	ProfileImg  string             `bson:"profile_img"` //Profile image from cloudinary (PUBLIC_ID)
	PhoneNumber string             `bson:"phone_number"`
	LoginToken  []LoginToken           `bson:"login_token"` //JWT Token List
}

type LoginDBReturn struct {
	UserId      string
	Name        string
	LastName    string
	ProfileImg  string //Profile image from cloudinary (PUBLIC_ID)
	PhoneNumber string
	LoginToken  []LoginToken //JWT Token List
}

type LoginAPIResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Name     string `json:"name"`
	LastName string `json:"last_name"`

	ProfileImg    string `json:"profile_img"` //Profile image from cloudinary (PUBLIC_ID)
	JWTLoginToken string `json:"login_token"` //JWT Token
}

type JWTLoginToken struct {
	Username    string `json:"username"`
	Name        string `json:"name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	ProfileImg  string `json:"profile_img"`
	Time        int64  `json:"time"`
}

/*
Generate Login Token
@[param] phoneNumber : string
@[return] string, string, error : LoginToken, HashLoginToken, error
*/
func GenerateLoginToken(salt string) (string, string, error) {
	//generate UUID Login Token
	LoginToken := uuid.NewString()
	hash := sha256.Sum256([]byte(os.Getenv("SALT_PREFIX_LOGINTOKEN") + LoginToken + salt))
	hashToString := hex.EncodeToString(hash[:])
	return LoginToken, hashToString, nil
}

func CheckLoginToken(token string, salt string, Hash string) bool {
	hashToken := sha256.Sum256([]byte(os.Getenv("SALT_PREFIX_LOGINTOKEN") + token + salt))
	hashTokenToString := hex.EncodeToString(hashToken[:])
	if hashTokenToString == Hash {
		return true
	}
	return false
}
