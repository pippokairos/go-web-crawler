package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type config struct {
	pages              map[string]PageData
	maxPages           int
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Add("User-Agent", "Crawler/1.0")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch page: %s", resp.Status)
	}

	if resp.Header.Get("Content-Type") == "" || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("content is not HTML")
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func (cfg *config) maxPagesReached() bool {
	defer func() { cfg.mu.Unlock() }()
	cfg.mu.Lock()
	return len(cfg.pages) >= cfg.maxPages
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	if cfg.maxPagesReached() {
		return
	}

	parsedRawCurrentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		log.Fatalf("Failed to parse current URL: %v", err)
	}

	if parsedRawCurrentURL.Host != cfg.baseURL.Host {
		return
	}

	normalizedRawCurrentUrl, err := normalizeURL(rawCurrentURL)
	if err != nil {
		log.Fatalf("Failed to normalize current URL: %v", err)
	}

	cfg.mu.Lock()
	if _, ok := cfg.pages[normalizedRawCurrentUrl]; ok {
		cfg.mu.Unlock()
		return
	}
	cfg.pages[normalizedRawCurrentUrl] = PageData{}
	cfg.mu.Unlock()

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Printf("Error fetching page %s: %v", rawCurrentURL, err)
		return
	}
	fmt.Println("crawled", rawCurrentURL)
	pageData := extractPageData(html, rawCurrentURL)

	cfg.mu.Lock()
	cfg.pages[normalizedRawCurrentUrl] = pageData
	cfg.mu.Unlock()

	for _, link := range pageData.OutgoingLinks {
		cfg.wg.Go(func() {
			defer func() { <-cfg.concurrencyControl }()
			cfg.concurrencyControl <- struct{}{}
			cfg.crawlPage(link)
		})
	}
}
