package amazon

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestS3PresignPreservesEndpointAndExpiration(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		endpoint   string
		disableSSL bool
		scheme     string
		host       string
	}{
		{"custom HTTPS", "objects.example.com", false, "https", "objects.example.com"},
		{"local HTTP", "localhost:9000", true, "http", "localhost:9000"},
		{"explicit scheme", "https://objects.example.com", true, "https", "objects.example.com"},
		{"AWS endpoint", "", false, "https", "s3.us-east-1.amazonaws.com"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			client := NewS3Client(testCase.endpoint, "test-access", "test-secret", "us-east-1", testCase.disableSSL)
			request, err := s3.NewPresignClient(client).PresignGetObject(context.Background(), &s3.GetObjectInput{
				Bucket: aws.String("files"), Key: aws.String("folder/a b.txt"),
			}, s3.WithPresignExpires(10*time.Minute))
			require.NoError(t, err)
			parsed, err := url.Parse(request.URL)
			require.NoError(t, err)
			assert.Equal(t, testCase.scheme, parsed.Scheme)
			assert.Equal(t, testCase.host, parsed.Host)
			assert.Equal(t, "/files/folder/a b.txt", parsed.Path)
			assert.Equal(t, "600", parsed.Query().Get("X-Amz-Expires"))
			assert.Contains(t, parsed.Query().Get("X-Amz-Credential"), "test-access/")
		})
	}
}

func TestS3PutUsesPathStyle(t *testing.T) {
	requests := make(chan string, 2)

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/files/folder/object.txt", request.URL.Path)
		assert.NotEmpty(t, request.Header.Get("Authorization"))

		switch request.Method {
		case http.MethodPut:
			body, err := io.ReadAll(request.Body)
			assert.NoError(t, err)
			assert.Equal(t, "payload", string(body))
			assert.Equal(t, "public-read", request.Header.Get("X-Amz-Acl"))

			requests <- "put"
		default:
			t.Errorf("unexpected method: %s", request.Method)
		}

		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewS3Client(server.URL, "test-access", "test-secret", "us-east-1", false)
	_, err := client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String("files"), Key: aws.String("folder/object.txt"),
		Body: bytes.NewReader([]byte("payload")), ACL: types.ObjectCannedACLPublicRead,
	})
	require.NoError(t, err)
	assert.Equal(t, "put", <-requests)
}
