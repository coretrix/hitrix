package s3

import (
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
)

func TestAmazonS3DeleteObjects(t *testing.T) {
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
		assert.Equal(t, []string{"first.txt", "folder/second.txt"}, deletion.Keys)
		writer.Header().Set("Content-Type", "application/xml")
		_, err = io.WriteString(writer, `<DeleteResult><Deleted><Key>first.txt</Key></Deleted>`+
			`<Deleted><Key>folder/second.txt</Key></Deleted></DeleteResult>`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	provider := NewAmazonS3(server.URL, "test-access", "test-secret", map[string]uint64{"public": 1},
		map[string]map[string]string{"public": {"test": "actual-bucket"}}, nil, "us-east-1", false, "test")
	assert.True(t, provider.DeleteObject("public", &entity.FileObject{StorageKey: "first.txt"},
		&entity.FileObject{StorageKey: "folder/second.txt"}))
}

func TestAmazonS3SignedURLUsesConfiguredBucket(t *testing.T) {
	provider := NewAmazonS3("https://objects.example.com", "test-access", "test-secret", map[string]uint64{"public": 1},
		map[string]map[string]string{"public": {"test": "actual-bucket"}}, nil, "us-east-1", false, "test")
	object := &entity.FileObject{StorageKey: "folder/a b.txt"}
	address, err := url.Parse(provider.GetObjectSignedURL("public", object, time.Minute))
	require.NoError(t, err)
	assert.Equal(t, "/actual-bucket/folder/a b.txt", address.Path)
	assert.Equal(t, "60", address.Query().Get("X-Amz-Expires"))
	require.Panics(t, func() { provider.GetObjectSignedURL("public", object, 0) })
}
