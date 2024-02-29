package cloudinary

import (
	"context"
	"errors"
	"log"
	"mime/multipart"
	"os"

	"github.com/cloudinary/cloudinary-go"
	"github.com/cloudinary/cloudinary-go/api/uploader"
)

func UploadBase64(ctx context.Context, base64Data string, FolderName string) (string, error) {

	var cloud_name = os.Getenv("CLOUDINARY_CLOUD_NAME")
	var api_key = os.Getenv("CLOUDINARY_API_KEY")
	var api_secret = os.Getenv("CLOUDINARY_API_SECRET")

	cld, err := cloudinary.NewFromParams(cloud_name, api_key, api_secret)
	if err != nil {
		log.Fatalln(err)
		return "", errors.New("connect to cloudinary failed")
	}

	resp, err := cld.Upload.Upload(ctx, base64Data, uploader.UploadParams{Folder: FolderName, ResourceType: "auto"})
	if err != nil {
		return "", errors.New("upload file failed")
	}
	return resp.PublicID, nil
}

func UploadFile(Context context.Context, File *multipart.FileHeader, FolderName string) (string, error) {
	var cloud_name = os.Getenv("CLOUDINARY_CLOUD_NAME")
	var api_key = os.Getenv("CLOUDINARY_API_KEY")
	var api_secret = os.Getenv("CLOUDINARY_API_SECRET")

	cld, err := cloudinary.NewFromParams(cloud_name, api_key, api_secret)
	if err != nil {
		log.Fatalln(err)
		return "", errors.New("connect to cloudinary failed")
	}

	f, err := File.Open()
	if err != nil {
		return "", errors.New("open file failed")
	}
	defer f.Close()

	resp, err := cld.Upload.Upload(Context, f, uploader.UploadParams{Folder: FolderName})
	if err != nil {
		return "", errors.New("upload file failed")
	}
	return resp.PublicID, nil
}
