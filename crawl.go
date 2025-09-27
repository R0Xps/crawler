package main

import (
	"fmt"
	"log"
	"net/url"
)

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		log.Printf("Error parsing URL %s: %v", rawBaseURL, err)
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		log.Printf("Error parsing URL %s: %v", rawCurrentURL, err)
		return
	}

	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		log.Printf("Error normalizing URL %s: %v", rawCurrentURL, err)
		return
	}

	if baseURL.Hostname() != currentURL.Hostname() {
		return
	}

	if _, ok := pages[normalizedURL]; ok {
		pages[normalizedURL]++
		return
	}

	pages[normalizedURL] = 1

	fmt.Println("crawling:", normalizedURL)

	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Println("Error getting HTML body:", err)
		return
	}
	urls, err := getURLsFromHTML(htmlBody, currentURL)
	if err != nil {
		log.Println("Error getting URLs from HTML:", err)
		return
	}

	for _, nextURL := range urls {
		crawlPage(rawBaseURL, nextURL, pages)
	}
}
