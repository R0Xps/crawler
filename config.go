package main

import (
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func (cfg *config) addPageVisit(normalizedURL string) (visited bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if _, visited = cfg.pages[normalizedURL]; !visited {
		cfg.pages[normalizedURL] = PageData{URL: normalizedURL}
	}
	return visited
}

func (cfg *config) setPageData(normalizedURL string, pageData PageData) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normalizedURL] = pageData
}

func (cfg *config) reachedMaxPages() bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	return len(cfg.pages) >= cfg.maxPages
}
