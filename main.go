package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	ec "github.com/cdzombak/exitcode_go"
)

var Version = "<dev>"
var ProductUserAgent = fmt.Sprintf("com.dzombak.raindrop-cks-blog-fixer/%s (github.com/cdzombak/raindrop-cks-blog-fixer / contact: chris@dzombak.com)", Version)

// Stats holds the processing statistics
type Stats struct {
	Found  int
	Fixed  int
	Errors int
}

// processBookmark processes a single bookmark and returns an error if processing
// should stop (e.g. rate limiting). It returns nil on success or non-fatal errors.
func processBookmark(ctx context.Context, bookmark Bookmark, raindropClient *RaindropClient, httpClient *http.Client, dryRun, verbose bool, stats *Stats) error {
	ctx, cancel := context.WithTimeout(ctx, 1*time.Minute)
	defer cancel()

	// Skip if already processed
	if slices.Contains(bookmark.Tags, "via:cks-blog-fixer") {
		if verbose {
			log.Printf("Skipping already processed bookmark: %s", bookmark.Title)
		}
		return nil
	}

	if verbose {
		log.Printf("Processing bookmark: %s (%s)", bookmark.Title, bookmark.Link)
	} else {
		log.Printf("Processing: %s", bookmark.Link)
	}

	// Fetch page and extract title
	title, err := FetchTitle(ctx, httpClient, bookmark.Link, ProductUserAgent)
	if err != nil {
		if errors.Is(err, ErrRateLimited) {
			return fmt.Errorf("rate limited fetching %s: %w", bookmark.Link, ErrRateLimited)
		}
		log.Printf("Error fetching title for %s: %v", bookmark.Link, err)
		stats.Errors++
		return nil
	}

	newTitle := "Chris's Wiki :: " + title

	// Prepare new tags
	newTags := make([]string, 0, len(bookmark.Tags)+1)
	for _, tag := range bookmark.Tags {
		if tag == "via:IFTTT" {
			continue
		}
		newTags = append(newTags, tag)
	}
	newTags = append(newTags, "via:cks-blog-fixer")

	if dryRun {
		log.Printf("  [dry-run] Would update title to: %s", newTitle)
		log.Printf("  [dry-run] Would set tags to: %v", newTags)
	} else {
		err = raindropClient.UpdateBookmark(bookmark.ID, newTitle, newTags)
		if err != nil {
			log.Printf("Error updating bookmark %s: %v", bookmark.Link, err)
			stats.Errors++
			return nil
		}
	}

	stats.Fixed++
	return nil
}

func main() {
	verbose := flag.Bool("verbose", false, "Print verbose information")
	dryRun := flag.Bool("dry-run", true, "Don't make any changes to Raindrop")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("raindrop-cks-blog-fixer %s\n", Version)
		os.Exit(ec.Success)
	}

	raindropToken := os.Getenv("RAINDROP_TOKEN")
	if raindropToken == "" {
		log.Println("RAINDROP_TOKEN environment variable is required")
		os.Exit(ec.NotConfigured)
	}

	raindropClient := NewRaindropClient(raindropToken, ProductUserAgent)
	httpClient := &http.Client{}
	stats := &Stats{}
	ctx := context.Background()

	page := 0
	totalProcessed := 0
	for {
		bookmarks, totalCount, err := raindropClient.SearchBookmarks("utcc.utoronto.ca", page)
		if err != nil {
			log.Fatalf("Error searching bookmarks: %v", err)
		}

		if page == 0 && *verbose {
			log.Printf("Found %d total bookmarks matching search", totalCount)
		}

		if len(bookmarks) == 0 {
			break
		}

		if *verbose {
			log.Printf("Processing page %d: %d CKS blog bookmarks", page+1, len(bookmarks))
		}

		for _, bookmark := range bookmarks {
			if err := processBookmark(ctx, bookmark, raindropClient, httpClient, *dryRun, *verbose, stats); err != nil {
				log.Fatalf("Fatal: %v", err)
			}
		}

		totalProcessed += len(bookmarks)
		if totalProcessed >= totalCount {
			break
		}

		page++
	}

	stats.Found = totalProcessed

	log.Printf("Summary: Found %d bookmarks, Fixed %d, Errors: %d",
		stats.Found, stats.Fixed, stats.Errors)

	if stats.Errors > 0 {
		os.Exit(ec.Failure)
	}
}
