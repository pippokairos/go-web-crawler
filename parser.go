package main

import (
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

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
	var urls []string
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
