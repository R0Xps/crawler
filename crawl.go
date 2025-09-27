package main

import (
	"fmt"
	"log"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	if cfg.reachedMaxPages() {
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

	if cfg.baseURL.Hostname() != currentURL.Hostname() {
		return
	}

	if cfg.addPageVisit(normalizedURL) {
		return
	}

	fmt.Println("crawling:", normalizedURL)

	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Println("Error getting HTML body:", err)
		return
	}

	pageData := extractPageData(htmlBody, rawCurrentURL)

	cfg.setPageData(normalizedURL, pageData)

	for _, nextURL := range pageData.OutgoingLinks {
		cfg.wg.Go(func() {
			cfg.concurrencyControl <- struct{}{}
			cfg.crawlPage(nextURL)
			<-cfg.concurrencyControl
		})
	}
}
