package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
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
		fmt.Println("resp:", resp)
		return "", fmt.Errorf("content is not HTML")
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func extractPageData(html, pageURL string) PageData {
	normalizedURL, err := normalizeURL(pageURL)
	if err != nil {
		log.Fatalf("Failed to normalize URL: %v", err)
	}

	parsedURL, err := url.Parse(fmt.Sprintf("https://%s", normalizedURL))
	if err != nil {
		log.Fatalf("Failed to parse URL: %v", err)
	}

	outgoingLinks, err := getURLsFromHTML(html, parsedURL)
	if err != nil {
		log.Fatalf("Failed to extract outgoing links: %v", err)
	}

	imageURLs, err := getImagesFromHTML(html, parsedURL)
	if err != nil {
		log.Fatalf("Failed to extract image URLs: %v", err)
	}

	return PageData{
		URL:            pageURL,
		H1:             getH1FromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks:  outgoingLinks,
		ImageURLs:      imageURLs,
	}
}

func normalizeURL(s string) (string, error) {
	parsedURL, err := url.Parse(s)
	if err != nil {
		return "", err
	}

	return parsedURL.Host + parsedURL.Path, nil
}

func getH1FromHTML(html string) string {
	doc := getDocFromHTML(html)
	h1Selection := doc.Find("h1")
	if h1Selection.Length() > 0 {
		return h1Selection.First().Text()
	}

	return ""
}

func getFirstParagraphFromHTML(html string) string {
	doc := getDocFromHTML(html)
	mainSelection := doc.Find("main")
	var pSelection *goquery.Selection
	if mainSelection.Length() > 0 {
		pSelection = mainSelection.Find("p")
	} else {
		pSelection = doc.Find("p")
	}

	return pSelection.First().Text()
}

func getURLsFromHTML(html string, baseURL *url.URL) ([]string, error) {
	return getURLsFromSelector(html, baseURL, "a", "href")
}

func getImagesFromHTML(html string, baseURL *url.URL) ([]string, error) {
	return getURLsFromSelector(html, baseURL, "img", "src")
}

func getURLsFromSelector(html string, baseURL *url.URL, selector, attr string) ([]string, error) {
	doc := getDocFromHTML(html)
	urls := []string{}
	doc.Find(fmt.Sprintf("%s[%s]", selector, attr)).Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr(attr)
		if exists {
			parsedURL, err := url.Parse(href)
			if err != nil {
				return
			}
			resolvedURL := baseURL.ResolveReference(parsedURL)
			urls = append(urls, resolvedURL.String())
		}
	})

	return urls, nil
}

func getDocFromHTML(html string) *goquery.Document {
	r := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		log.Fatal(err)
	}

	return doc
}
