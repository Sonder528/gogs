package database

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gogs.io/gogs/internal/errx"
)

func TestNormalizeWebhookURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic URL",
			input:    "https://example.com/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with trailing slash",
			input:    "https://example.com/webhook/",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase scheme",
			input:    "HTTPS://example.com/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase host",
			input:    "https://EXAMPLE.COM/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase scheme and host",
			input:    "HTTPS://EXAMPLE.COM/webhook/",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with query string",
			input:    "https://example.com/webhook?token=abc123",
			expected: "https://example.com/webhook?token=abc123",
		},
		{
			name:     "URL with query string and trailing slash",
			input:    "https://example.com/webhook/?token=abc123",
			expected: "https://example.com/webhook?token=abc123",
		},
		{
			name:     "URL with fragment",
			input:    "https://example.com/webhook#section",
			expected: "https://example.com/webhook#section",
		},
		{
			name:     "root path",
			input:    "https://example.com/",
			expected: "https://example.com/",
		},
		{
			name:     "empty path",
			input:    "https://example.com",
			expected: "https://example.com",
		},
		{
			name:     "multiple trailing slashes",
			input:    "https://example.com/webhook//",
			expected: "https://example.com/webhook/",
		},
		{
			name:     "invalid URL (should return as-is)",
			input:    "not-a-url",
			expected: "not-a-url",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := normalizeWebhookURL(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestErrWebhookURLAlreadyExist(t *testing.T) {
	err := ErrWebhookURLAlreadyExist{
		args: errx.Args{
			"url": "https://example.com/webhook",
		},
	}

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.Equal(t, "https://example.com/webhook", err.URL())
	assert.Contains(t, err.Error(), "https://example.com/webhook")
}

func TestErrWebhookURLAlreadyExist_URLNotFound(t *testing.T) {
	err := ErrWebhookURLAlreadyExist{
		args: errx.Args{},
	}

	assert.Equal(t, "<url not found>", err.URL())
}

func TestIsErrWebhookURLAlreadyExist(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "ErrWebhookURLAlreadyExist",
			err: ErrWebhookURLAlreadyExist{
				args: errx.Args{"url": "https://example.com/webhook"},
			},
			expected: true,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "other error",
			err:      assert.AnError,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsErrWebhookURLAlreadyExist(test.err)
			assert.Equal(t, test.expected, result)
		})
	}
}
