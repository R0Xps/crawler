package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatal("required arguments: <website> <maxConcurrency> <maxPages>")
	}
	if len(os.Args) > 4 {
		log.Fatal("too many arguments provided")
	}
	rawBaseUrl := os.Args[1]
	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal("maxConcurrency must be an integer:", os.Args[2])
	}

	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatal("maxPages must be an integer:", os.Args[3])
	}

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
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Go(func() {
		cfg.concurrencyControl <- struct{}{}
		cfg.crawlPage(rawBaseUrl)
		<-cfg.concurrencyControl
	})
	cfg.wg.Wait()
	err = writeCSVReport(cfg.pages, "report.csv")
	if err != nil {
		log.Fatal("failed to write csv report:", err)
	}
}
