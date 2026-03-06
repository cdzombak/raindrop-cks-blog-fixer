package main

import (
	"os"
	"testing"
)

func TestExtractTitle(t *testing.T) {
	f, err := os.Open("test_content/BackgroundingTypes.html")
	if err != nil {
		t.Fatalf("failed to open test file: %v", err)
	}
	defer f.Close()

	title, err := ExtractTitle(f)
	if err != nil {
		t.Fatalf("ExtractTitle returned error: %v", err)
	}

	want := "The various sorts of backgrounding in Unix"
	if title != want {
		t.Errorf("got %q, want %q", title, want)
	}
}
