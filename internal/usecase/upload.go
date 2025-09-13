package usecase

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

type UploadUsecase struct {
	s3PresignClient *s3.PresignClient
	bucketName      string
}

func NewUploadUsecase() *UploadUsecase {
	accountID := os.Getenv("R2_ENDPOINT")
	accessKeyID := os.Getenv("R2_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("R2_SECRET_ACCESS_KEY")
	bucketName := os.Getenv("R2_BUCKET_NAME")

	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: accountID,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithEndpointResolverWithOptions(r2Resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyID, accessKeySecret, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		log.Fatalf("failed to load AWS config: %v", err)
	}

	s3Client := s3.NewFromConfig(cfg)
	presignClient := s3.NewPresignClient(s3Client)

	return &UploadUsecase{
		s3PresignClient: presignClient,
		bucketName:      bucketName,
	}
}

type GenerateUploadURLInput struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	UserID      string `json:"-"`
}

type GenerateUploadURLOutput struct {
	UploadURL      string `json:"uploadUrl"`
	FinalObjectURL string `json:"finalObjectUrl"`
}

func (uc *UploadUsecase) GenerateUploadURL(ctx context.Context, input GenerateUploadURLInput) (*GenerateUploadURLOutput, error) {
	objectKey := fmt.Sprintf("users/%s/profile-%s", input.UserID, uuid.NewString())

	presignedURL, err := uc.s3PresignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(uc.bucketName),
		Key:         aws.String(objectKey),
		ContentType: aws.String(input.ContentType),
	}, s3.WithPresignExpires(15*time.Minute))

	if err != nil {
		return nil, fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	finalURL := fmt.Sprintf("%s/%s/%s", os.Getenv("R2_ENDPOINT"), uc.bucketName, objectKey)

	return &GenerateUploadURLOutput{
		UploadURL:      presignedURL.URL,
		FinalObjectURL: finalURL,
	}, nil
}
