package oss

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/coretrix/hitrix/pkg/entity"
	"github.com/coretrix/hitrix/service/component/amazon"
	clockmocks "github.com/coretrix/hitrix/service/component/clock/mocks"
)

func TestAmazonOSSSignedURLExpiration(t *testing.T) {
	now := time.Now()
	clock := &clockmocks.FakeSysClock{}
	clock.On("Now").Return(now)
	provider := &AmazonOSS{
		client:       amazon.NewS3Client("https://objects.example.com", "test-access", "test-secret", "us-east-1", false),
		clockService: clock, ctx: context.Background(),
		namespaces: namespacesConfig{"files": {Name: "actual-bucket"}},
	}
	object := &entity.FileObject{StorageKey: "folder/a b.txt"}
	signedURL, err := provider.GetObjectSignedURL("files", object, now.Add(5*time.Minute))
	require.NoError(t, err)
	parsed, err := url.Parse(signedURL)
	require.NoError(t, err)
	assert.Equal(t, "/actual-bucket/folder/a b.txt", parsed.Path)
	assert.Equal(t, "300", parsed.Query().Get("X-Amz-Expires"))

	_, err = provider.GetObjectSignedURL("files", object, now)
	assert.Error(t, err)
	_, err = provider.GetObjectSignedURL("files", object, now.Add(-time.Minute))
	assert.Error(t, err)
}

func TestAmazonOSSDeleteUsesNamespaceBucket(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, "/actual-bucket", request.URL.Path)
		assert.True(t, request.URL.Query().Has("delete"))
		data, err := io.ReadAll(request.Body)
		assert.NoError(t, err)
		var deletion struct {
			Keys []string `xml:"Object>Key"`
		}
		assert.NoError(t, xml.Unmarshal(data, &deletion))
		assert.Equal(t, []string{"folder/file.txt"}, deletion.Keys)
		writer.Header().Set("Content-Type", "application/xml")
		_, err = io.WriteString(writer, `<DeleteResult><Deleted><Key>folder/file.txt</Key></Deleted></DeleteResult>`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	provider := &AmazonOSS{
		client: amazon.NewS3Client(server.URL, "test-access", "test-secret", "us-east-1", false),
		ctx:    context.Background(), namespaces: namespacesConfig{"files": {Name: "actual-bucket"}},
	}
	require.NoError(t, provider.DeleteObject("files", &entity.FileObject{StorageKey: "folder/file.txt"}))
}
