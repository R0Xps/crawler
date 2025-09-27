package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("no website provided")
	}
	if len(os.Args) > 2 {
		log.Fatal("too many arguments provided")
	}
	rawBaseUrl := os.Args[1]
	fmt.Println("starting crawl of:", rawBaseUrl)

	pages := make(map[string]int)
	crawlPage(rawBaseUrl, rawBaseUrl, pages)
	fmt.Println("Seen pages:")
	for k, v := range pages {
		fmt.Printf("%d - %s\n", v, k)
	}
}
