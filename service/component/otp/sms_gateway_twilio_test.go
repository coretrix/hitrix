package otp

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twilio/twilio-go/client"
)

type twilioTestTransport func(*http.Request) (*http.Response, error)

func (transport twilioTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestTwilioVerifyResponsesAfterSDKUpgrade(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		status int
		body   string
		exists bool
		valid  bool
	}{
		{"approved", 200, `{"status":"approved","valid":true}`, true, true},
		{"pending", 200, `{"status":"pending","valid":false}`, true, false},
		{"missing validity", 200, `{"status":"pending"}`, true, false},
		{"expired", 404, `{"code":20404,"status":404,"message":"not found"}`, false, false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			provider := NewTwilioSMSOTPProvider("AC00000000000000000000000000000000", "testauth", "test-verification")
			provider.Client.Client.(*client.Client).HTTPClient = &http.Client{Transport: twilioTestTransport(
				func(request *http.Request) (*http.Response, error) {
					assert.Equal(t, http.MethodPost, request.Method)
					assert.Equal(t, "/v2/Services/test-verification/VerificationCheck", request.URL.Path)
					require.NoError(t, request.ParseForm())
					assert.Equal(t, "+10000000000", request.Form.Get("To"))
					assert.Equal(t, "123456", request.Form.Get("Code"))

					return &http.Response{StatusCode: testCase.status, Header: http.Header{"Content-Type": {"application/json"}},
						Body: io.NopCloser(strings.NewReader(testCase.body))}, nil
				},
			)}
			_, _, exists, valid, err := provider.VerifyOTP(&Phone{Number: "+10000000000"}, "123456", "")
			require.NoError(t, err)
			assert.Equal(t, testCase.exists, exists)
			assert.Equal(t, testCase.valid, valid)
		})
	}
}
