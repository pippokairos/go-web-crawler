package main

import (
	"log"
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

func getDocFromHTML(html string) *goquery.Document {
	r := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		log.Fatal(err)
	}

	return doc
}
