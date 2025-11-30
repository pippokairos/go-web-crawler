package main

import (
	"fmt"
	"os"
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

	fmt.Println("starting crawl of:", websites[0])

	page, err := getHTML(websites[0])
	if err != nil {
		fmt.Println("error fetching page:", err)
		os.Exit(1)
	}

	fmt.Println(page)
}
