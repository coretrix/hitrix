package sentry

import (
	"context"
	"testing"

	sdk "github.com/getsentry/sentry-go"
	"github.com/stretchr/testify/assert"
)

func TestConfiguredTraceSamplingSurvivesSDKUpgrade(t *testing.T) {
	previousClient := sdk.CurrentHub().Client()

	t.Cleanup(func() { sdk.CurrentHub().BindClient(previousClient) })

	for _, rate := range []float64{0, 1} {
		service := Init("https://public@example.invalid/1", "test", "test", &rate)
		client := sdk.CurrentHub().Client()
		span := service.StartSpan(context.Background(), "test.operation")

		expected := sdk.SampledFalse
		if rate == 1 {
			expected = sdk.SampledTrue
		}

		assert.Equal(t, expected, span.Sampled)
		// No event is captured or finished, so the test never sends a request.
		client.Close()
	}
}
