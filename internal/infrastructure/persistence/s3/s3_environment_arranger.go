package infrastructure

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3EnvironmentArranger struct {
	client     *s3.Client
	bucketName string
}

func NewS3EnvironmentArranger(client *s3.Client, bucketName string) *S3EnvironmentArranger {
	return &S3EnvironmentArranger{
		client:     client,
		bucketName: bucketName,
	}
}

func (a *S3EnvironmentArranger) Arrange() error {
	doesExist, err := a.doesBucketExist(a.bucketName)
	if err != nil {
		return err
	}

	if !doesExist {
		err = a.createBucket(a.bucketName)
		if err != nil {
			return err
		}
	}

	err = a.cleanUpBucket(a.bucketName)
	if err != nil {
		return err
	}

	return nil
}

func (a *S3EnvironmentArranger) doesBucketExist(bucketName string) (bool, error) {
	var contToken *string

	for {
		response, err := a.client.ListBuckets(context.Background(), &s3.ListBucketsInput{
			ContinuationToken: contToken,
		})
		if err != nil {
			return false, err
		}

		for _, bucket := range response.Buckets {
			if *bucket.Name == bucketName {
				return true, nil
			}
		}

		contToken = response.ContinuationToken
		if contToken == nil {
			break
		}
	}

	return false, nil
}

func (a *S3EnvironmentArranger) createBucket(bucketName string) error {
	_, err := a.client.CreateBucket(context.Background(), &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		return err
	}

	return nil
}

func (a *S3EnvironmentArranger) cleanUpBucket(bucketName string) error {
	var contToken *string

	for {
		response, err := a.client.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
			Bucket:            aws.String(bucketName),
			ContinuationToken: contToken,
		})
		if err != nil {
			return err
		}

		var objects []types.ObjectIdentifier

		for _, object := range response.Contents {
			objects = append(objects, types.ObjectIdentifier{
				Key: object.Key,
			})
		}

		if len(objects) > 0 {
			_, err = a.client.DeleteObjects(context.Background(), &s3.DeleteObjectsInput{
				Bucket: aws.String(bucketName),
				Delete: &types.Delete{
					Objects: objects,
				},
			})
			if err != nil {
				return err
			}
		}

		contToken = response.ContinuationToken
		if contToken == nil {
			break
		}
	}

	return nil
}
