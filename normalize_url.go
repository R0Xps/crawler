package main

import (
	"fmt"
	"net/url"
	"strings"
)

func normalizeURL(raw string) (string, error) {
	parsedURL, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	normalized := parsedURL.Host + parsedURL.Path
	normalized = strings.ToLower(normalized)
	normalized = strings.TrimSuffix(normalized, "/")
	return normalized, nil
}
