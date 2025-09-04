package models

import (
	"database/sql/driver"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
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
	fmt.Println("Marshal")
	return json.Marshal(t.Format(time.RFC1123))
}

func (t *RfcTime) UnmarshalJSON(bytes []byte) error {
	fmt.Println("Unmarshal")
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
	fmt.Println("Scan")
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
	fmt.Println("Value")
	return driver.Value(time.Time(t)), nil
}

type RssChannel struct {
	XMLName     xml.Name  `xml:"rss"                   json:"-" gorm:"-"`
	ChId        uint      `xml:"-"                              gorm:"primaryKey;autoIncrement:true"`
	Url         string    `xml:"-"`
	Title       string    `xml:"channel>title"`
	Description string    `xml:"channel>description"`
	Link        string    `xml:"-"                     json:"-"`
	Links       []string  `xml:"channel>link"          json:"-" gorm:"-"` // <link> <atom:link> <atom10:link>
	Build       RfcTime   `xml:"channel>lastBuildDate" json:"build"`
	PubDate     RfcTime   `xml:"channel>pubDate"       json:"pub"`
	Lang        string    `xml:"channel>language"`
	Items       []RssItem `xml:"channel>item"                   gorm:"foreignKey:ChannelId"`
}

type RssItem struct {
	XMLName   xml.Name `xml:"item"          gorm:"-"`
	ItId      uint     `xml:"-"             gorm:"primaryKey;autoIncrement:true"`
	Title     string   `xml:"title"`
	Link      string   `xml:"link"`
	Descr     string   `xml:"description"`
	PubDate   RfcTime  `xml:"pubDate"`
	ChannelId uint     `xml:"-"`
}

func (rss *RssChannel) loadFromXml(content []byte) error {
	return xml.Unmarshal(content, rss)
}

func (rss *RssChannel) Validate() error {
	// TODO: strip spaces
	for _, link := range rss.Links {
		if link != "" {
			rss.Link = link
			break
		}
	}
	for i, item := range rss.Items {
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
