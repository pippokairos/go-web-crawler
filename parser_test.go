package main

import "testing"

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
