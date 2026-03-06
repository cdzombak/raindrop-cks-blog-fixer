package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ErrRateLimited is returned when the CKS blog server responds with HTTP 429.
var ErrRateLimited = errors.New("rate limited by server")

// ExtractTitle extracts the post title from a CKS blog HTML page.
func ExtractTitle(r io.Reader) (string, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return "", fmt.Errorf("parsing HTML: %w", err)
	}

	title := strings.TrimSpace(doc.Find("div.titlehack h2").First().Text())
	if title == "" {
		return "", fmt.Errorf("title not found in page")
	}
	return title, nil
}

// FetchTitle fetches a CKS blog page and extracts its title.
func FetchTitle(ctx context.Context, client *http.Client, pageURL string, userAgent string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", pageURL, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return "", fmt.Errorf("fetching %s: %w", pageURL, ErrRateLimited)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s fetching %s", resp.Status, pageURL)
	}

	return ExtractTitle(resp.Body)
}
