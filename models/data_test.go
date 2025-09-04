package models

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// func TestXmlImport(t *testing.T) {
// 	_, file, _, _ := runtime.Caller(0)
// 	TestDataDir := filepath.Join(filepath.Dir(file), "..", "build-testdata")
// 	f := filepath.Join(TestDataDir, "test-8.xml")
// 	content, err := os.ReadFile(f)
// 	if nil != err {
// 		t.Fatalf("%s\n%v\n", f, err)
// 	}
// 	var rss RssChannel
// 	err = xml.Unmarshal(content, &rss)
// 	if err != nil {
// 		t.Fatalf("Error unmarshalling: %v", err)
// 	}
// 	its := rss.Items
// 	if len(its) != 2 {
// 		t.Errorf("Wrong amoung of items: %d; should be 2", len(its))
// 	}
// 	if its[0].Title != "Blah Title" {
// 		t.Errorf("Wrong title")
// 	}
// 	if time.Time(its[0].PubDate).IsZero() {
// 		t.Errorf("Wrong parsing of valid date")
// 	}
// 	if !time.Time(its[1].PubDate).IsZero() {
// 		t.Errorf("Wrong parsing of wrong date")
// 	}
// }

// type Person struct {
// 	XMLName xml.Name `xml:"person"`
// 	Name    string   `xml:"name"`
// 	Phone   []string `xml:"phone,omitempty"`
// }

// func TestTmp(t *testing.T) {
// 	x := `<person xmlns:atom="http://www.w3.org/2005/Atom">
// 			<name>Oliver</name>
// 			<phone>111</phone>
// 			<atom:phone href="6666" />
// 		</person>`
// 	var p Person
// 	err := xml.Unmarshal([]byte(x), &p)
// 	t.Logf("P:%s", p)
// 	if err != nil {
// 		t.Fatalf("Error reading test data dir: %v", err)
// 	}
// }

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
		channelFromFile(&rss, filepath.Join(testDataDir, file))
		// t.Logf("%s", rss.Build.Format(time.RFC1123))
		// t.Logf("%s", rss.PubDate.Format(time.RFC1123))
		t.Logf("Url:<%s>", rss.Url)
		its := rss.Items
		if len(its) == 0 {
			t.Errorf("No items found")
		}
		// for _, item := range its {
		// 	// t.Logf("%s", item.PubDate.Format(time.RFC1123))
		// 	if item.PubDate.IsZero() {
		// 		t.Errorf("###### Pub Date is zero: %s", file)
		// 	}
		// 	// t.Logf("Title: %s", item.Title)
		// }
		t.Logf("Test file %s: OK", file)
	}
}
