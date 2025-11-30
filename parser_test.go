package main

import (
	"net/url"
	"reflect"
	"testing"
)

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

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name: "h1 missing",
			html: `
<html>
  <body>
    <h2>Welcome</h2>
    <main>
      <p>This is the first paragraph.</p>
      <p>This is the second paragraph.</p>
    </main>
  </body>
</html>
`,
			expected: "",
		},
		{
			name: "h1 present",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<main>
			<p>This is the first paragraph.</p>
			<p>This is the second paragraph.</p>
		</main>
	</body>
</html>
`,
			expected: "Main Title",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected h1: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name: "main present, paragraph present",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<p>This is the first paragraph outside main.</p>
		<main>
			<p>This is the first paragraph.</p>
			<p>This is the second paragraph.</p>
		</main>
	</body>
</html>
`,
			expected: "This is the first paragraph.",
		},
		{
			name: "main missing, paragraph present",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<p>This is the first paragraph.</p>
		<p>This is the second paragraph.</p>
	</body>
</html>
`,
			expected: "This is the first paragraph.",
		},
		{
			name: "main present, paragraph missing",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<main>
			<div>No paragraphs here.</div>
		</main>
	</body>
</html>
`,
			expected: "",
		},
		{
			name: "main missing, paragraph missing",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<div>No paragraphs here.</div>
	</body>
</html>
`,
			expected: "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected first paragraph: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		html     string
		expected []string
	}{
		{
			name: "no links",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<p>No links here.</p>
	</body>
</html>
`,
			expected: []string{},
		},
		{
			name: "absolute link",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <a href="https://example.com/link1">Link 1</a>
		<span>Not a link</span>
	</body>
</html>
`,
			expected: []string{"https://example.com/link1"},
		},
		{
			name: "relative link",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <a href="/relative/path">Relative Link</a>
		<span>Not a link</span>
	</body>
</html>
`,
			expected: []string{"https://example.com/relative/path"},
		},
		{
			name: "multiple links",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <a href="https://example.com/link1">Link 1</a>
	  <a href="/link2">Link 2</a>
	  <a href="https://example.com/link3">Link 3</a>
	</body>
</html>
`,
			expected: []string{
				"https://example.com/link1",
				"https://example.com/link2",
				"https://example.com/link3",
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.url)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", err)
				return
			}

			actual, err := getURLsFromHTML(tc.html, baseURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if len(actual) == 0 && len(tc.expected) == 0 {
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		html     string
		expected []string
	}{
		{
			name: "no images",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<p>No images here.</p>
	</body>
</html>
`,
			expected: []string{},
		},
		{
			name: "image with absolute src",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <img src="https://example.com/image.png" alt="Test image">
		<span>Not an image</span>
	</body>
</html>
`,
			expected: []string{"https://example.com/image.png"},
		},
		{
			name: "image with relative src",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <img src="/image.png" alt="Test image">
		<span>Not an image</span>
	</body>
</html>
`,
			expected: []string{"https://example.com/image.png"},
		},
		{
			name: "multiple links",
			url:  "https://example.com",
			html: `
<html>
	<body>
	  <img src="https://example.com/image1.png" alt="Test image 1">
	  <img src="/image2.png" alt="Test image 2">
	  <img src="https://example.com/image3.jpg" alt="Test image 3">
	</body>
</html>
`,
			expected: []string{
				"https://example.com/image1.png",
				"https://example.com/image2.png",
				"https://example.com/image3.jpg",
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.url)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", err)
				return
			}

			actual, err := getImagesFromHTML(tc.html, baseURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		html     string
		expected PageData
	}{
		{
			name: "no data",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<span>Test</span>
	</body>
</html>
`,
			expected: PageData{
				URL:            "https://example.com",
				H1:             "",
				FirstParagraph: "",
				OutgoingLinks:  []string{},
				ImageURLs:      []string{},
			},
		},
		{
			name: "full data",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<p>This is the first paragraph.</p>
		<a href="https://example.com/link1">Link 1</a>
		<img src="/image.png" alt="Test image">
	</body>
</html>
`,
			expected: PageData{
				URL:            "https://example.com",
				H1:             "Main Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://example.com/link1"},
				ImageURLs:      []string{"https://example.com/image.png"},
			},
		},
		{
			name: "no images",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<main>
			<p>This is the first paragraph.</p>
		</main>
		<a href="/link">Link</a>
	</body>
</html>
`,
			expected: PageData{
				URL:            "https://example.com",
				H1:             "Main Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://example.com/link"},
				ImageURLs:      []string{},
			},
		},
		{
			name: "no links",
			url:  "https://example.com",
			html: `
<html>
	<body>
		<h1>Main Title</h1>
		<p>This is the first paragraph.</p>
		<img src="https://example.com/image1.png" alt="Test image 1">
	</body>
</html>
`,
			expected: PageData{
				URL:            "https://example.com",
				H1:             "Main Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{},
				ImageURLs:      []string{"https://example.com/image1.png"},
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.html, tc.url)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
