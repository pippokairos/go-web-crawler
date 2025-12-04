# Go Web Crawler

A concurrent web crawler written in Go that extracts page data and generates a CSV report.

## Features

- Concurrent crawling with configurable parallelism
- Stays within the same domain as the starting URL
- Extracts H1 headings, first paragraphs, outgoing links, and image URLs
- Exports results to CSV format

## Usage

```bash
go run . <website> <max_concurrency> <max_pages>
```

**Arguments:**

- `website` - The starting URL to crawl
- `max_concurrency` - Maximum number of concurrent requests
- `max_pages` - Maximum number of pages to crawl

**Example:**

```bash
go run . https://example.com 5 100
```

This will crawl up to 100 pages from example.com using 5 concurrent workers and generate a `report.csv` file.

## Requirements

- Go 1.25.4 or higher

## Dependencies

- `github.com/PuerkitoBio/goquery` - HTML parsing and DOM manipulation

## Installation

```bash
go mod download
```

## Output

The crawler generates a `report.csv` file containing:

- URL
- H1 heading
- First paragraph text
- Outgoing links
- Image URLs
