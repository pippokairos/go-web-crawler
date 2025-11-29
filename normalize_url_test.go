package main

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		{
			name:     "remove scheme",
			inputURL: "https://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
		{
			name:     "remove www and scheme",
			inputURL: "http://www.example.com/test",
			expected: "www.example.com/test",
		},
		{
			name:     "no scheme",
			inputURL: "example.com/home",
			expected: "example.com/home",
		},
		{
			name:     "with port",
			inputURL: "https://example.com:8080/page",
			expected: "example.com:8080/page",
		},
		{
			name:     "only domain",
			inputURL: "https://example.com",
			expected: "example.com",
		},
		{
			name:     "complex path",
			inputURL: "http://sub.domain.com/path/to/resource?query=123",
			expected: "sub.domain.com/path/to/resource",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
