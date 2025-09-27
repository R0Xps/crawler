package main

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "single h1 element",
			inputHTML: "<html><body><h1>test h1</h1></body></html>",
			expected:  "test h1",
		},
		{
			name:      "no h1 elements",
			inputHTML: "<html><body></body></html>",
			expected:  "",
		},
		{
			name:      "multiple h1 elements",
			inputHTML: "<html><body><h1>test h1 #1</h1><h1>test h1 #2</h1><h1>test h1 #3</h1></body></html>",
			expected:  "test h1 #1",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "single p element no main tag",
			inputHTML: "<html><body><p>test p<p></body></html>",
			expected:  "test p",
		},
		{
			name:      "no p elements",
			inputHTML: "<html><body></body></html>",
			expected:  "",
		},
		{
			name:      "multiple p elements no main tag",
			inputHTML: "<html><body><p>test p #1</p><p>test p #2</p><p>test p #3</p></body></html>",
			expected:  "test p #1",
		},
		{
			name:      "multiple p elements none in main tag",
			inputHTML: "<html><body><main></main><p>test p #1</p><p>test p #2</p><p>test p #3</p></body></html>",
			expected:  "",
		},
		{
			name:      "multiple p elements one in main tag",
			inputHTML: "<html><body><p>test p #1</p><main><p>test p #2</p></main><p>test p #3</p></body></html>",
			expected:  "test p #2",
		},
		{
			name:      "multiple p elements in main tag",
			inputHTML: "<html><body><main><p>test p #1</p><p>test p #2</p><p>test p #3</p></main></body></html>",
			expected:  "test p #1",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	cases := []struct {
		name          string
		inputURL      string
		inputBody     string
		expected      []string
		errorContains string
	}{
		{
			name:     "absolute URL",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
	<body>
		<a href="https://blog.boot.dev">
			<span>Boot.dev</span>
		</a>
	</body>
</html>
`,
			expected: []string{"https://blog.boot.dev"},
		},
		{
			name:     "relative URL",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
	<body>
		<a href="/path/one">
			<span>Boot.dev</span>
		</a>
	</body>
</html>
`,
			expected: []string{"https://blog.boot.dev/path/one"},
		},
		{
			name:     "absolute and relative URLs",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
	<body>
		<a href="/path/one">
			<span>Boot.dev</span>
		</a>
		<a href="https://other.com/path/one">
			<span>Boot.dev</span>
		</a>
	</body>
</html>
`,
			expected: []string{"https://blog.boot.dev/path/one", "https://other.com/path/one"},
		},
		{
			name:     "no href",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
	<body>
		<a>
			<span>Boot.dev</span>
		</a>
	</body>
</html>
`,
			expected: nil,
		},
		{
			name:     "bad HTML",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html body>
	<a href="path/one">
		<span>Boot.dev</span>
	</a>
</html body>
`,
			expected: []string{"https://blog.boot.dev/path/one"},
		},
		{
			name:     "invalid href URL",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
	<body>
		<a href=":\\invalidURL">
			<span>Boot.dev</span>
		</a>
	</body>
</html>
`,
			expected: nil,
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: couldn't parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getURLsFromHTML(tc.inputBody, baseURL)

			if err != nil && !strings.Contains(err.Error(), tc.errorContains) {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err != nil && tc.errorContains == "" {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err == nil && tc.errorContains != "" {
				t.Errorf("Test %v - '%s' FAIL: expected error containing '%v', got none.", i, tc.name, tc.errorContains)
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s' FAIL: expected URLs %v, got URLs %v", i, tc.name, tc.expected, actual)
				return
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name          string
		htmlBody      string
		baseURL       string
		expected      []string
		errorContains string
	}{
		{
			name:     "single image with absolute source",
			htmlBody: `<html><body><img src="https://blog.boot.dev/logo.png"></body></html>`,
			baseURL:  "https://blog.boot.dev",
			expected: []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:     "multiple images with absolute sources",
			htmlBody: `<html><body><img src="https://blog.boot.dev/logo.png"><img src="https://cdn.boot.dev/banner.jpg"></body></html>`,
			baseURL:  "https://blog.boot.dev",
			expected: []string{"https://blog.boot.dev/logo.png", "https://cdn.boot.dev/banner.jpg"},
		},
		{
			name:     "single image with relative source",
			htmlBody: `<html><body><img src="/logo.png"></body></html>`,
			baseURL:  "https://blog.boot.dev",
			expected: []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:     "multiple images with relative sources",
			htmlBody: `<html><body><img src="/logo.png"><img src="/banner.jpg"></body></html>`,
			baseURL:  "https://blog.boot.dev",
			expected: []string{"https://blog.boot.dev/logo.png", "https://blog.boot.dev/banner.jpg"},
		},
		{
			name:     "multiple images with relative and absolute sources",
			htmlBody: `<html><body><img src="/logo.png"><img src="https://cdn.boot.dev/banner.jpg"></body></html>`,
			baseURL:  "https://blog.boot.dev",
			expected: []string{"https://blog.boot.dev/logo.png", "https://cdn.boot.dev/banner.jpg"},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.baseURL)
			if err != nil {
				t.Errorf("Test %v - '%s' unexpected error while parsing base url: %v", i, tc.name, err)
			}
			actual, err := getImagesFromHTML(tc.htmlBody, baseURL)
			if err != nil && !strings.Contains(err.Error(), tc.errorContains) {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err != nil && tc.errorContains == "" {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err == nil && tc.errorContains != "" {
				t.Errorf("Test %v - '%s' FAIL: expected error containing '%v', got none.", i, tc.name, tc.errorContains)
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
