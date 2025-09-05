package models

import (
	"database/sql/driver"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
	"time"
)

type RfcTime time.Time // type definition (not alias!)

func (t *RfcTime) IsZero() bool {
	return time.Time(*t).IsZero()
}

func (t *RfcTime) Format(f string) string {
	return time.Time(*t).Format(f)
}

func (t RfcTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.Format(time.RFC1123))
}

func (t *RfcTime) UnmarshalJSON(bytes []byte) error {
	var ts string
	err := json.Unmarshal(bytes, &ts)
	if err != nil {
		return err
	}
	var tm time.Time
	// TODO: common code:
	// try Mon, 19 Jun 2023 10:13:58 WAT
	tm, err = time.Parse(time.RFC1123, ts)
	// try Mon, 19 Jun 2023 10:13:58 +0100
	if err != nil {
		tm, err = time.Parse(time.RFC1123Z, ts)
	}
	if err != nil {
		*t = RfcTime{}
		return nil // silencing
	}
	*t = RfcTime(tm)
	return nil
}

func (ct RfcTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(time.Time(ct).Format(time.RFC1123), start)
}

func (ct *RfcTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		*ct = RfcTime{}
		return nil // silencing
	}
	// try Mon, 19 Jun 2023 10:13:58 WAT
	t, err := time.Parse(time.RFC1123, s)
	// try Mon, 19 Jun 2023 10:13:58 +0100
	if err != nil {
		t, err = time.Parse(time.RFC1123Z, s)
	}
	if err != nil {
		*ct = RfcTime{}
		return nil // silencing
	}
	*ct = RfcTime(t)
	return nil
}

func (t *RfcTime) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		d, err := time.Parse(time.RFC1123, string(v))
		if err != nil {
			return err
		}
		*t = RfcTime(d)
	case string:
		d, err := time.Parse(time.RFC1123, v)
		if err != nil {
			return err
		}
		*t = RfcTime(d)
	case time.Time:
		*t = RfcTime(v)
	case nil:
		*t = RfcTime{}
	default:
		return fmt.Errorf("error sql.Scan() RfcTime from: %#v", v)
	}
	return nil
}

func (t RfcTime) Value() (driver.Value, error) {
	return driver.Value(time.Time(t)), nil
}

type RssChannel struct {
	XMLName xml.Name  `xml:"rss"                   json:"-"      gorm:"-"`
	Id      uint      `xml:"-"                     json:"id"     gorm:"primaryKey;autoIncrement:true"`
	Url     string    `xml:"-"                     json:"url"`
	Title   string    `xml:"channel>title"         json:"title"`
	Descr   string    `xml:"channel>description"   json:"desr"`
	Link    string    `xml:"-"                     json:"link"`
	Links   []string  `xml:"channel>link"          json:"-"      gorm:"-"` // <link> <atom:link> <atom10:link>
	Build   RfcTime   `xml:"channel>lastBuildDate" json:"build"`
	PubDate RfcTime   `xml:"channel>pubDate"       json:"pub"`
	Lang    string    `xml:"channel>language"      json:"lang"`
	Items   []RssItem `xml:"channel>item"          json:"-"      gorm:"foreignKey:ChId"`
}

type RssItem struct {
	XMLName xml.Name `xml:"item"          json:"-"      gorm:"-"`
	Id      uint     `xml:"-"             json:"id"     gorm:"primaryKey;autoIncrement:true"`
	Title   string   `xml:"title"         json:"title"`
	Link    string   `xml:"link"          json:"link"`
	Descr   string   `xml:"description"   json:"descr"`
	PubDate RfcTime  `xml:"pubDate"       json:"pub"`
	ChId    uint     `xml:"-"             json:"chid"`
}

func (rss *RssChannel) loadFromXml(content []byte) error {
	return xml.Unmarshal(content, rss)
}

func (rss *RssChannel) Validate() error {
	for _, link := range rss.Links {
		if link != "" {
			rss.Link = strings.TrimSpace(link) // TODO: trim while unmarshalling
			break
		}
	}
	rss.Title = strings.TrimSpace(rss.Title)
	rss.Descr = strings.TrimSpace(rss.Descr)
	for i, item := range rss.Items {
		rss.Items[i].Title = strings.TrimSpace(item.Title)
		rss.Items[i].Link = strings.TrimSpace(item.Link)
		rss.Items[i].Descr = strings.TrimSpace(item.Descr)
		if item.PubDate.IsZero() {
			if !rss.Build.IsZero() {
				rss.Items[i].PubDate = rss.Build
			} else {
				// TODO: if both are zero ???
				rss.Items[i].PubDate = rss.PubDate
			}
		}
	}
	return nil
}

func channelFromFile(rss *RssChannel, file string) error {
	content, err := os.ReadFile(file)
	if nil != err {
		return err
	}
	err = rss.loadFromXml(content)
	if err != nil {
		return err
	}
	return rss.Validate()
}
