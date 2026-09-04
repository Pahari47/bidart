package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type R2Storage struct {
	client *s3.Client
	bucket string
}

func NewR2Storage(
	accountID string,
	accessKey string,
	secretKey string,
	bucket string,
) *R2Storage {
	creds := credentials.NewStaticCredentialsProvider(
		accessKey,
		secretKey,
		"",
	)

	client := s3.New(s3.Options{
		Region: "auto",
		Credentials: creds,
		BaseEndpoint: aws.String(
			fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID),
		),
	})
	return &R2Storage{
		client: client,
		bucket: bucket,
	}
}

func (r *R2Storage) CreateUploadURL(
	ctx context.Context,
	key string,
	contentType string,
) (string, error) {
	presigner := s3.NewPresignClient(r.client)

	result, err := presigner.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(r.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", err
	}

	return result.URL, nil
}

func (r *R2Storage) CreateDownloadURL(
	ctx context.Context,
	key string,
) (string, error) {
	presigner := s3.NewPresignClient(r.client)

	result, err := presigner.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(r.bucket),
			Key:    aws.String(key),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", err
	}

	return result.URL, nil
}
