package infrastructure

import (
	"context"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var client *s3.Client
var reader *S3Reader
var arranger *S3EnvironmentArranger

func TestMain(m *testing.M) {
	// BeforeAll
	var err error
	config := S3ConfigFromEnv()
	client, err = NewS3Client(config)
	if err != nil {
		log.Fatalf("Failed to create S3 client: %v", err)
	}
	reader = NewS3Reader(client)
	arranger = NewS3EnvironmentArranger(client, "test-bucket")

	// Run all tests
	code := m.Run()

	// AfterAll

	os.Exit(code)
}

func setup(t *testing.T) {
	// BeforeEach
	arranger.Arrange()

	t.Cleanup(func() {
		// AfterEach
	})
}

func putObject(client *s3.Client, bucket string, key string, body string) {
	_, err := client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   strings.NewReader(body),
	})
	if err != nil {
		log.Fatalf("Failed to put object: %v", err)
	}
}

func Test_S3Reader_should_fail_when_the_s3_uri_is_invalid(t *testing.T) {
	setup(t)

	tests := []struct {
		name     string
		uri      string
		expected string
	}{
		{
			name:     "unsupported scheme http",
			uri:      "http://test-bucket/path/to/key",
			expected: "unsupported scheme: http. S3 uris are in the format s3://<bucket>/path/to/key",
		},
		{
			name:     "unsupported scheme empty",
			uri:      "test-bucket/path/to/key",
			expected: "unsupported scheme: . S3 uris are in the format s3://<bucket>/path/to/key",
		},
		{
			name:     "missing bucket empty host",
			uri:      "s3://",
			expected: "missing bucket in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key",
		},
		{
			name:     "missing bucket with path",
			uri:      "s3:///path/to/key",
			expected: "missing bucket in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key",
		},
		{
			name:     "missing key no slash",
			uri:      "s3://test-bucket",
			expected: "missing object key in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key",
		},
		{
			name:     "missing key trailing slash",
			uri:      "s3://test-bucket/",
			expected: "missing object key in s3 uri. S3 uris are in the format s3://<bucket>/path/to/key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := reader.Read(tt.uri)
			if err == nil {
				t.Fatalf("Expected error, got nil")
			}
			if err.Error() != tt.expected {
				t.Fatalf("Unexpected error.\nExpected: %q\nActual:   %q", tt.expected, err.Error())
			}
		})
	}
}

func Test_S3Reader_should_fail_when_the_object_does_not_exist(t *testing.T) {
	setup(t)

	_, err := reader.Read("s3://test-bucket/path/to/non/existing-object")

	if err == nil {
		t.Fatalf("Expected error, got nil")
	}
}

func Test_S3Reader_should_return_the_content_of_the_s3_object(t *testing.T) {
	setup(t)

	var expected = "Hello, world!"
	putObject(client, "test-bucket", "path/to/existing-object", expected)

	actual, _ := reader.Read("s3://test-bucket/path/to/existing-object")

	if actual != expected {
		t.Fatalf("Expected S3 content to be %s, got %s", expected, actual)
	}
}
