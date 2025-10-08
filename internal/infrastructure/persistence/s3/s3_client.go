package infrastructure

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Config struct {
	Region   *string
	Endpoint *string
}

func S3ConfigFromEnv() S3Config {
	bucketRegion := os.Getenv("AWS_S3_REGION")
	endpoint := os.Getenv("AWS_S3_ENDPOINT")

	cfg := S3Config{}

	if bucketRegion != "" {
		cfg.Region = &bucketRegion
	}

	if endpoint != "" {
		cfg.Endpoint = &endpoint
	}

	return cfg
}

func NewS3Client(c S3Config) (*s3.Client, error) {
	var cfg aws.Config
	var err error

	if c.Region == nil {
		cfg, err = config.LoadDefaultConfig(context.Background())
	} else {
		cfg, err = config.LoadDefaultConfig(context.Background(), config.WithRegion(*c.Region))
	}

	if err != nil {
		return nil, err
	}

	svc := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if c.Endpoint != nil {
			o.UsePathStyle = true
			o.BaseEndpoint = c.Endpoint
		}
	})

	return svc, nil
}
