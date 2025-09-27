package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"sync"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("no website provided")
	}
	if len(os.Args) > 2 {
		log.Fatal("too many arguments provided")
	}
	rawBaseUrl := os.Args[1]
	baseURL, err := url.Parse(rawBaseUrl)
	if err != nil {
		log.Fatal("failed to parse base url", baseURL)
	}

	fmt.Println("starting crawl of:", rawBaseUrl)

	pages := make(map[string]PageData)

	cfg := config{
		pages:              pages,
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, 10),
		wg:                 &sync.WaitGroup{},
		maxPages:           100,
	}

	cfg.wg.Go(func() {
		cfg.concurrencyControl <- struct{}{}
		cfg.crawlPage(rawBaseUrl)
		<-cfg.concurrencyControl
	})
	cfg.wg.Wait()
	fmt.Println("Seen pages:")
	for k, v := range cfg.pages {
		fmt.Printf("- %s: %+v\n", k, v)
	}
}
