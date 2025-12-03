package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("usage: go run main.go <website> <max concurrency> <max pages>")
		os.Exit(1)
	}

	website := os.Args[1]
	maxConcurrency := os.Args[2]
	maxPages := os.Args[3]

	maxConcurrencyInt, err := strconv.Atoi(maxConcurrency)
	if err != nil || maxConcurrencyInt <= 0 {
		fmt.Println("invalid max concurrency value:", maxConcurrency)
		os.Exit(1)
	}

	maxPagesInt, err := strconv.Atoi(maxPages)
	if err != nil || maxPagesInt <= 0 {
		fmt.Println("invalid max pages value:", maxPages)
		os.Exit(1)
	}

	fmt.Println("starting crawl of", website)

	websiteURL, err := url.Parse(website)
	if err != nil {
		fmt.Println("Failed to parse base URL:", err)
		os.Exit(1)
	}

	cfg := &config{
		pages:              make(map[string]PageData),
		maxPages:           maxPagesInt,
		baseURL:            websiteURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrencyInt),
		wg:                 &sync.WaitGroup{},
	}
	cfg.crawlPage(website)
	cfg.wg.Wait()

	fmt.Println("crawl complete\npages:")
	for url := range cfg.pages {
		fmt.Println(url)
	}
}
