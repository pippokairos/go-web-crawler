package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

func main() {
	websites := os.Args[1:]

	if len(websites) == 0 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(websites) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	website := websites[0]
	fmt.Println("starting crawl of", website)

	websiteURL, err := url.Parse(website)
	if err != nil {
		fmt.Println("Failed to parse base URL:", err)
		os.Exit(1)
	}

	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            websiteURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, 10),
		wg:                 &sync.WaitGroup{},
	}
	cfg.crawlPage(website)
	cfg.wg.Wait()

	fmt.Println("crawl complete\npages:")
	for url := range cfg.pages {
		fmt.Println(url)
	}
}
