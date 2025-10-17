package main

import (
	"context"

	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

var (
	s3Client   *s3.Client
	bucketName string
	ctx        context.Context
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	bucketName = os.Getenv("S3_BUCKET")
	ctx = context.TODO()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	s3Client = s3.NewFromConfig(cfg)

}

func UploadData(filepath string) {
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)

	}

	defer file.Close()
	filename := file.Name()
	_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &bucketName,
		Key:    &filename,
		Body:   file,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("the data is uploaded")

}
func downloadFile(key, dest string) {
	res, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucketName,
		Key:    &key,
	})
	if err != nil {
		log.Fatal("Download failed==> :", err.Error())
	}
	defer res.Body.Close()
	outFile, err := os.Create(dest)
	if err != nil {
		log.Fatal("==>", err)
	}
	_, err = outFile.ReadFrom(res.Body)
	if err != nil {
		log.Fatal("==>", err)
	}
	log.Println("the file is downloaded to  ", dest)

}
func Del(key string) {
	_, err := s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &bucketName,
		Key:    &key,
	})
	if err != nil {
		log.Fatal("Delete failed:", err)
	}

	log.Println("Deleted:", key)

}

func main() {
	// UploadData("images/aws.png")                 // upload local file
	// downloadFile("images/aws.png", "downloads/aws.png") // download to local
	Del("images/aws.png")

}
