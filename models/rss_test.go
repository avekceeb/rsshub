package models

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestEncoding(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	testFile := filepath.Join(filepath.Dir(file), "..", "build-testdata", "rss091.xml")
	var rss RssChannel
	if err := channelFromFile(&rss, testFile); err != nil {
		t.Errorf("<%s>", err)
	}
	its := rss.Items
	if len(its) != 100 {
		t.Errorf("No items found")
	}
	if rss.Title != "Folha de S.Paulo - Opinião - Principal" {
		t.Errorf("ISO-8859-1 decoding error!")
	}
	for _, item := range its {
		if item.PubDate.IsZero() {
			t.Errorf("Pub Date is zero for rss091.xml")
		}
	}
}

func TestXmlUnmarshall(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	testDataDir := filepath.Join(filepath.Dir(file), "..", "build-testdata")
	testFiles, err := os.ReadDir(testDataDir)
	if err != nil {
		t.Fatalf("Error reading test data dir: %v", err)
	}
	for _, entry := range testFiles {
		if entry.IsDir() {
			continue
		}
		file := entry.Name()
		matched, err := filepath.Match("test-[0-9]*.xml", file)
		if err != nil {
			log.Printf("Error matching %s: %v", file, err)
			continue
		}
		if !matched {
			continue
		}
		var rss RssChannel
		if err := channelFromFile(&rss, filepath.Join(testDataDir, file)); err != nil {
			t.Errorf("Error loading from file: %s", err)
		}
		// t.Logf("Link:<%s>", rss.Link)
		its := rss.Items
		if len(its) == 0 {
			t.Errorf("No items found")
		}
		for _, item := range its {
			// t.Logf("%s", item.PubDate.Format(time.RFC1123))
			if item.PubDate.IsZero() {
				t.Errorf("Pub Date is zero: %s", file)
			}
		}
	}
}
