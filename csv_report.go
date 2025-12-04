package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	writer := csv.NewWriter(file)
	if err = writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}); err != nil {
		return err
	}

	for pageUrl, pageData := range pages {
		outgoingLinkURLs := strings.Join(pageData.OutgoingLinks, ";")
		imageURLs := strings.Join(pageData.ImageURLs, ";")
		writer.Write([]string{
			pageUrl,
			pageData.H1,
			pageData.FirstParagraph,
			outgoingLinkURLs,
			imageURLs,
		})
	}

	return nil
}
