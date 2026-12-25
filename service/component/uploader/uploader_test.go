package uploader

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tus/tusd/v2/pkg/filestore"
	tusd "github.com/tus/tusd/v2/pkg/handler"
	"github.com/tus/tusd/v2/pkg/memorylocker"
	"google.golang.org/api/option"

	"github.com/coretrix/hitrix/service/component/amazon"
)

func TestGetStoreSupportsCurrentCloudClients(t *testing.T) {
	s3Client := amazon.NewS3Client("localhost:9000", "test-access", "test-secret", "us-east-1", true)
	assert.IsType(t, &AmazonStore{}, GetStore(s3Client, "files"))

	googleClient, err := storage.NewClient(context.Background(), option.WithoutAuthentication())

	require.NoError(t, err)
	defer func() { require.NoError(t, googleClient.Close()) }()

	assert.IsType(t, &GoogleStore{}, GetStore(googleClient, "files"))
}

func TestTUSUploadResumeReadAndDelete(t *testing.T) {
	composer := tusd.NewStoreComposer()
	store := filestore.New(t.TempDir())
	store.UseIn(composer)
	memorylocker.New().UseIn(composer)
	upload := NewTUSDUploader(tusd.Config{BasePath: "/files/", StoreComposer: composer}, "files")
	handler := upload.Middleware(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPost:
			upload.PostFile(writer, request)
		case http.MethodPatch:
			upload.PatchFile(writer, request)
		case http.MethodHead:
			upload.HeadFile(writer, request)
		case http.MethodGet:
			upload.GetFile(writer, request)
		case http.MethodDelete:
			upload.DelFile(writer, request)
		}
	}))

	server := httptest.NewServer(http.StripPrefix("/files/", handler))
	defer server.Close()

	send := func(method, address, body, offset string) (int, http.Header, string) {
		t.Helper()

		request, err := http.NewRequest(method, address, bytes.NewBufferString(body))
		require.NoError(t, err)
		request.Header.Set("Tus-Resumable", "1.0.0")

		if method == http.MethodPost {
			request.Header.Set("Upload-Length", "6")
		}

		if method == http.MethodPatch {
			request.Header.Set("Content-Type", "application/offset+octet-stream")
			request.Header.Set("Upload-Offset", offset)
		}

		response, err := server.Client().Do(request)

		require.NoError(t, err)
		defer func() { require.NoError(t, response.Body.Close()) }()

		data, err := io.ReadAll(response.Body)
		require.NoError(t, err)

		return response.StatusCode, response.Header, string(data)
	}

	status, headers, body := send(http.MethodPost, server.URL+"/files/", "", "")
	require.Equal(t, http.StatusCreated, status, body)

	location := headers.Get("Location")
	require.NotEmpty(t, location)
	status, headers, body = send(http.MethodPatch, location, "abc", "0")
	require.Equal(t, http.StatusNoContent, status, body)
	assert.Equal(t, "3", headers.Get("Upload-Offset"))
	status, headers, body = send(http.MethodHead, location, "", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.Equal(t, "3", headers.Get("Upload-Offset"))
	status, headers, body = send(http.MethodPatch, location, "def", "3")
	require.Equal(t, http.StatusNoContent, status, body)
	assert.Equal(t, "6", headers.Get("Upload-Offset"))

	status, _, body = send(http.MethodGet, location, "", "")
	require.Equal(t, http.StatusOK, status, body)
	assert.Equal(t, "abcdef", body)
	status, _, body = send(http.MethodDelete, location, "", "")
	require.Equal(t, http.StatusNoContent, status, body)
	status, _, _ = send(http.MethodHead, location, "", "")
	assert.Equal(t, http.StatusNotFound, status)
}
