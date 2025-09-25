package models

import (
	"bytes"
	"encoding/xml"
	"html/template"
	"os"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

type RssChannel struct {
	XMLName      xml.Name  `xml:"rss"                   json:"-"      gorm:"-"`
	Id           uint      `xml:"-"                     json:"id"     gorm:"primaryKey;autoIncrement:true"`
	Url          string    `xml:"-"                     json:"url"`
	Title        string    `xml:"channel>title"         json:"title"`
	Descr        string    `xml:"channel>description"   json:"desr"`
	Link         string    `xml:"-"                     json:"link"`
	Links        []string  `xml:"channel>link"          json:"-"      gorm:"-"` // <link> <atom:link> <atom10:link>
	Build        RfcTime   `xml:"channel>lastBuildDate" json:"build"`
	PubDate      RfcTime   `xml:"channel>pubDate"       json:"pub"    gorm:"-"`
	Lang         string    `xml:"channel>language"      json:"lang"`
	Items        []RssItem `xml:"channel>item"          json:"-"      gorm:"foreignKey:ChId"`
	LastUpdateOK bool      `xml:"-"`
	Selected     bool      `xml:"-"                     json:"-"      gorm:"-"` // TODO: get rid of it
}

type RssItem struct {
	XMLName xml.Name `xml:"item"          json:"-"      gorm:"-"`
	Id      uint     `xml:"-"             json:"id"     gorm:"primaryKey;autoIncrement:true"`
	Title   string   `xml:"title"         json:"title"`
	Link    string   `xml:"link"          json:"link"`
	Descr   string   `xml:"description"   json:"descr"`
	PubDate RfcTime  `xml:"pubDate"       json:"pub"`
	Keep    bool     `xml:"-"             json:"-"`
	ChId    uint     `xml:"-"             json:"chid"`
}

func (rss *RssChannel) LoadFromXml(content []byte) error {
	// this is because of encoding
	// xml: encoding "ISO-8859-1" declared but Decoder.CharsetReader is nil
	reader := bytes.NewReader(content)
	decoder := xml.NewDecoder(reader)
	decoder.Strict = true
	decoder.CharsetReader = charset.NewReaderLabel
	return decoder.Decode(&rss)
	// for UTF-8 only this one is enough:
	// return xml.Unmarshal(content, rss)
}

func (rss *RssChannel) Validate() {
	for _, link := range rss.Links {
		if link != "" {
			rss.Link = strings.TrimSpace(link) // TODO: trim while unmarshalling
			break
		}
	}
	rss.Title = strings.TrimSpace(rss.Title)
	rss.Descr = strings.TrimSpace(rss.Descr)
	latestItemTime := RfcTime{}
	for i, item := range rss.Items {
		rss.Items[i].Title = strings.TrimSpace(item.Title)
		rss.Items[i].Link = strings.TrimSpace(item.Link)
		rss.Items[i].Descr = strings.TrimSpace(item.Descr)
		if item.PubDate.IsZero() { // TODO: get fallback date outside loop
			if !rss.Build.IsZero() {
				rss.Items[i].PubDate = rss.Build
			} else if !rss.PubDate.IsZero() {
				rss.Items[i].PubDate = rss.PubDate
			} else {
				rss.Items[i].PubDate = RfcTime(time.Now()) // TODO: take it once?
			}
		} else {
			if time.Time(item.PubDate).After(time.Time(latestItemTime)) {
				latestItemTime = item.PubDate
			}
		}
	}
	if time.Time(latestItemTime).After(time.Time(rss.Build)) {
		rss.Build = latestItemTime
	}
	if rss.Build.IsZero() {
		rss.Build = RfcTime(time.Now())
	}
}

func (it *RssItem) UnescapeDescr() template.HTML {
	return template.HTML(it.Descr)
}

func channelFromFile(rss *RssChannel, file string) error {
	content, err := os.ReadFile(file)
	if nil != err {
		return err
	}
	err = rss.LoadFromXml(content)
	if err != nil {
		return err
	}
	rss.Validate()
	return nil
}
