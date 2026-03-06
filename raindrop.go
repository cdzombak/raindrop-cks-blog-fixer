package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// RaindropClient handles interactions with the Raindrop API
type RaindropClient struct {
	token     string
	client    *http.Client
	baseURL   string
	userAgent string
}

// Bookmark represents a Raindrop bookmark
type Bookmark struct {
	ID    int64    `json:"_id"`
	Title string   `json:"title"`
	Link  string   `json:"link"`
	Tags  []string `json:"tags"`
}

// SearchResponse represents the response from Raindrop's search API
type SearchResponse struct {
	Items []Bookmark `json:"items"`
	Count int        `json:"count"`
}

// NewRaindropClient creates a new Raindrop API client
func NewRaindropClient(token, userAgent string) *RaindropClient {
	return &RaindropClient{
		token:     token,
		client:    &http.Client{},
		baseURL:   "https://api.raindrop.io/rest/v1",
		userAgent: userAgent,
	}
}

// SearchBookmarks searches for bookmarks matching the query, paginated
func (c *RaindropClient) SearchBookmarks(query string, page int) ([]Bookmark, int, error) {
	params := url.Values{}
	params.Set("search", query)
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("perpage", "50")

	req, err := http.NewRequest("GET", c.baseURL+"/raindrops/0?"+params.Encode(), nil)
	if err != nil {
		return nil, 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, 0, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var result SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("decoding response: %w", err)
	}

	var filtered []Bookmark
	for _, b := range result.Items {
		if isCKSSpaceURL(b.Link) {
			filtered = append(filtered, b)
		}
	}

	return filtered, result.Count, nil
}

// UpdateBookmark updates a bookmark's title and tags
func (c *RaindropClient) UpdateBookmark(id int64, title string, tags []string) error {
	data := map[string]any{
		"title": title,
		"tags":  tags,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshaling data: %w", err)
	}

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/raindrop/%d", c.baseURL, id), strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// isCKSSpaceURL checks if a URL is under CKS's space on utcc.utoronto.ca
func isCKSSpaceURL(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	return parsed.Host == "utcc.utoronto.ca" && strings.HasPrefix(parsed.Path, "/~cks/space/")
}
