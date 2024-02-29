package cloudflare

import (
	"errors"
	"strings"
	"mime"
	"mime/multipart"

	"context"
	"log"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"os"
)

func UploadFile(File *multipart.FileHeader, FileName string, BucketName string) (bool, error) {
	var accountId = os.Getenv("CLOUDFLARE_R2_ACCOUNT_ID")
	var accessKeyId = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_ID")
	var accessKeySecret = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_SECRET")

	//check if file type is not type exe , bat , sh , php , py , js , html , css , cmd, vbs , cpp , c , h, hpp
	excludeTypes := []string{"exe", "bat", "sh", "py", "js", "html", "css", "cmd", "vbs", "cpp", "c", "h", "hpp"}
	ext := strings.TrimPrefix(mime.TypeByExtension(File.Filename), ".")
	for _, excludeTypes := range excludeTypes {
		if ext == excludeTypes {
			return false, errors.New("file type not allowed")
		}
	}


	// Upload file to R2 cloudflare
	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountId),
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
	config.WithEndpointResolverWithOptions(r2Resolver),
	config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")),
	config.WithRegion("auto"),);
	if err != nil {
		log.Fatal(err)
		return false, errors.New("upload file failed")
	}

	client := s3.NewFromConfig(cfg)
	f, err := File.Open()

	if err != nil {
		return false, errors.New("upload file failed")
	}
	defer f.Close()
	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: &BucketName,
		Key:    aws.String(FileName),
		Body:   f,
	})
	if err != nil {
		return false, errors.New("upload file failed")
	}
	return true, nil
}

func DeleteFile(FileName string, BucketName string) (bool, error) {
	var accountId = os.Getenv("CLOUDFLARE_R2_ACCOUNT_ID")
	var accessKeyId = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_ID")
	var accessKeySecret = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_SECRET")

	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountId),
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithEndpointResolverWithOptions(r2Resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		log.Fatal(err)
		return false, errors.New("connect to cloudflare R2 failed")
	}

	client := s3.NewFromConfig(cfg)

	// Prepare the delete object input
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(BucketName), // s3 bucket name
		Key:    aws.String(FileName),  // object key
	}

	// Delete the object
	_, err = client.DeleteObject(context.TODO(), input)
	if err != nil {
		//log.Fatal(err)
		return false, err
	}

	return true, nil
}

func GetUrlFile(FileName string, BucketName string) (string, error){
	var accountId = os.Getenv("CLOUDFLARE_R2_ACCOUNT_ID")
	var accessKeyId = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_ID")
	var accessKeySecret = os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_SECRET")

	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountId),
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithEndpointResolverWithOptions(r2Resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		log.Fatal(err)
		return "", errors.New("connect to cloudflare R2 failed")
	}

	client := s3.NewFromConfig(cfg)

	presignClient := s3.NewPresignClient(client)

	presignResult, err := presignClient.PresignPutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(FileName),
	})

	if err != nil {
		log.Fatal("get url file failed")
		return "", errors.New("get url file failed")
	}

	return presignResult.URL, nil
}