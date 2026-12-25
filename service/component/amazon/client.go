package amazon

import (
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// NewS3Client preserves the configured endpoint and path-style bucket addressing.
func NewS3Client(endpoint, accessKeyID, secretAccessKey, region string, disableSSL bool) *s3.Client {
	if endpoint != "" && !strings.Contains(endpoint, "://") {
		scheme := "https://"
		if disableSSL {
			scheme = "http://"
		}

		endpoint = scheme + endpoint
	}

	configuration := aws.Config{
		Region:      region,
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, "")),
	}

	return s3.NewFromConfig(configuration, func(options *s3.Options) {
		options.UsePathStyle = true
		if endpoint != "" {
			options.BaseEndpoint = aws.String(endpoint)
		}
	})
}
