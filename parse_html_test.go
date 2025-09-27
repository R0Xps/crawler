package main

import (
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
