package licenseplaterecognizer

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type plateRecognizerTestTransport func(*http.Request) (*http.Response, error)

func (transport plateRecognizerTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestPlateRecognizerRecognizeFromImage(t *testing.T) {
	transportError := errors.New("test transport failure")
	testCases := []struct {
		name           string
		region         string
		status         int
		body           string
		transportError error
		want           []string
		wantError      string
	}{
		{
			name:   "recognizes and normalizes plates",
			region: "bg",
			status: http.StatusCreated,
			body:   `{"results":[{"plate":"bp9716cx"},{"plate":"ca1234ab"}]}`,
			want:   []string{"BP9716CX", "CA1234AB"},
		},
		{
			name:   "omits unspecified region",
			status: http.StatusCreated,
			body:   `{"results":[{"plate":"bp9716cx"}]}`,
			want:   []string{"BP9716CX"},
		},
		{
			name:   "no plates detected",
			status: http.StatusCreated,
			body:   `{"results":[]}`,
			want:   []string{},
		},
		{
			name:      "rejects rate limit response",
			status:    http.StatusTooManyRequests,
			body:      `{"detail":"request limit reached"}`,
			wantError: "expected status code 201 but service returned  429",
		},
		{
			name:      "rejects invalid JSON",
			status:    http.StatusCreated,
			body:      `invalid JSON`,
			wantError: "invalid character",
		},
		{
			name:      "rejects empty plate",
			status:    http.StatusCreated,
			body:      `{"results":[{"plate":""}]}`,
			wantError: "service returned empty license plate",
		},
		{
			name:           "propagates transport error",
			transportError: transportError,
			wantError:      transportError.Error(),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			originalTransport := http.DefaultTransport

			t.Cleanup(func() { http.DefaultTransport = originalTransport })

			requestCount := 0
			http.DefaultTransport = plateRecognizerTestTransport(func(request *http.Request) (*http.Response, error) {
				requestCount++

				assert.Equal(t, http.MethodPost, request.Method)
				assert.Equal(t, "https://api.platerecognizer.com/v1/plate-reader/", request.URL.String())
				assert.Equal(t, "Token test-api-key", request.Header.Get("Authorization"))
				assert.Equal(t, "application/x-www-form-urlencoded", request.Header.Get("Content-Type"))
				require.NoError(t, request.ParseForm())
				assert.Equal(t, "aGVsbG8=", request.PostForm.Get("upload"))

				if testCase.region == "" {
					assert.NotContains(t, request.PostForm, "regions")
				} else {
					assert.Equal(t, testCase.region, request.PostForm.Get("regions"))
				}

				if testCase.transportError != nil {
					return nil, testCase.transportError
				}

				return &http.Response{
					StatusCode: testCase.status,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(testCase.body)),
				}, nil
			})

			plateRecognizer := NewPlateRecognizer("test-api-key")
			got, err := plateRecognizer.RecognizeFromImage("aGVsbG8=", testCase.region)

			assert.Equal(t, 1, requestCount)

			if testCase.wantError != "" {
				require.ErrorContains(t, err, testCase.wantError)
				assert.Nil(t, got)

				if testCase.transportError != nil {
					assert.ErrorIs(t, err, testCase.transportError)
				}

				return
			}

			require.NoError(t, err)
			assert.Equal(t, testCase.want, got)
		})
	}
}
