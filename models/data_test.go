package models

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestXmlImport(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	TestDataDir := filepath.Join(filepath.Dir(file), "..", "build-testdata")
	f := filepath.Join(TestDataDir, "test-1.xml")
	content, err := os.ReadFile(f)
	if nil != err {
		t.Fatalf("%s\n%v\n", f, err)
	}
	var rss RssChannel
	err = xml.Unmarshal(content, &rss)
	if err != nil {
		t.Fatal()
	}
	its := rss.Items
	if len(its) != 2 {
		t.Errorf("Wrong amoung of items: %d; should be 2", len(its))
	}
	if its[0].Title != "Blah Title" {
		t.Errorf("Wrong title")
	}
	if time.Time(its[0].PubDate).IsZero() {
		t.Errorf("Wrong parsing of valid date")
	}
	if !time.Time(its[1].PubDate).IsZero() {
		t.Errorf("Wrong parsing of wrong date")
	}
}
