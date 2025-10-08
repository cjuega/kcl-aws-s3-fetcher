package infrastructure

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3ObjectRef struct {
	Bucket string
	Key    string
}

type S3Reader struct {
	s3 *s3.Client
}

func NewS3Reader(client *s3.Client) *S3Reader {
	return &S3Reader{
		s3: client,
	}
}

func (r *S3Reader) Read(s3Uri string) (string, error) {
	s3Object, err := parseS3Uri(s3Uri)
	if err != nil {
		return "", err
	}

	_, err = r.s3.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(s3Object.Bucket),
		Key:    aws.String(s3Object.Key),
	})
	if err != nil {
		return "", err
	}

	resp, err := r.s3.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s3Object.Bucket),
		Key:    aws.String(s3Object.Key),
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func parseS3Uri(s3Uri string) (*S3ObjectRef, error) {
	u, err := url.Parse(s3Uri)
	if err != nil {
		return nil, err
	}

	if u.Scheme != "s3" {
		return nil, fmt.Errorf("unsupported scheme: %s. S3 uris are in the format s3://<bucket>/path/to/key", u.Scheme)
	}

	bucket := u.Host
	if bucket == "" {
		return nil, fmt.Errorf("missing bucket in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key")
	}

	rawPath := strings.TrimPrefix(u.EscapedPath(), "/")
	key, err := url.PathUnescape(rawPath)
	if err != nil {
		return nil, fmt.Errorf("invalid object path in s3 uri: %w. S3 uris are in the format s3://<bucket>/path/to/key", err)
	}
	if key == "" {
		return nil, fmt.Errorf("missing object key in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key")
	}

	return &S3ObjectRef{
		Bucket: bucket,
		Key:    key,
	}, nil
}
