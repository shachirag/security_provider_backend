package database

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/apigatewaymanagementapi"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/ses"
)

var (
	sesClient *ses.Client
	s3Client  *s3.Client
	apiClient *apigatewaymanagementapi.Client
)

func SetupAWSClient() error {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Printf("error: %v", err)
		return err
	}
	s3Client = s3.NewFromConfig(cfg)
	sesClient = ses.NewFromConfig(cfg)
	apiClient = apigatewaymanagementapi.NewFromConfig(cfg)

	// apiCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-east-1"))
	// if err != nil {
	// 	log.Printf("error loading API Gateway config: %v", err)
	// 	return err
	// }
	// apiClient = apigatewaymanagementapi.NewFromConfig(apiCfg)

	return nil
}

func GetS3Uploader() *manager.Uploader {
	return manager.NewUploader(s3Client)
}

func GetSesClient() *ses.Client {
	return sesClient
}

func GetApiClient() *apigatewaymanagementapi.Client {
	return apiClient
}
