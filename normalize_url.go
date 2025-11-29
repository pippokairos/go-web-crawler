package main

import "net/url"

func normalizeURL(s string) (string, error) {
	parsedURL, err := url.Parse(s)
	if err != nil {
		return "", err
	}

	return parsedURL.Host + parsedURL.Path, nil
}
