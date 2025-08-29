package models

import (
	"database/sql/driver"
	"encoding/xml"
	"fmt"
	"os"
	"time"

	"gorm.io/gorm"
)

// type definition (not alias!)
type RfcTime time.Time

func (t *RfcTime) IsZero() bool {
	return time.Time(*t).IsZero()
}

func (t *RfcTime) Format(f string) string {
	return time.Time(*t).Format(f)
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

// type Building struct {
// 	ID        uint   `gorm:"primaryKey"`
// 	Name      string
// 	StartTime MyTime `gorm:"type:TIME"` // Specify database type if needed
// 	EndTime   MyTime `gorm:"type:TIME"`
// }

// type User struct {
// 	FirstName string `gorm:"index:idx_user_name"`
// 	LastName  string `gorm:"index:idx_user_name"`
// }

type Product struct {
	gorm.Model         // Provides ID, CreatedAt, UpdatedAt, DeletedAt fields
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
}

// or xml:"-"
type RssChannel struct {
	XMLName     xml.Name  `xml:"rss"           gorm:"-"`
	ChId        uint      `xml:"id,omitempty"  gorm:"primaryKey;autoIncrement:true"`
	Title       string    `xml:"channel>title"`
	Description string    `xml:"channel>description"`
	Link        string    `xml:"channel>link"`
	Build       RfcTime   `xml:"channel>lastBuildDate"`
	PubDate     RfcTime   `xml:"channel>pubDate"`
	Lang        string    `xml:"channel>language"`
	Items       []RssItem `xml:"channel>item"  gorm:"foreignKey:ItId"`
}

type RssItem struct {
	XMLName xml.Name `xml:"item"          gorm:"-"`
	ItId    uint     `xml:"id,omitempty"  gorm:"primaryKey;autoIncrement:true"`
	Title   string   `xml:"title"`
	Link    string   `xml:"link"`
	Descr   string   `xml:"description"`
	// Guid string `xml:guid`
	PubDate RfcTime `xml:"pubDate"`
}

func channelFromFile(rss *RssChannel, file string) error {
	content, err := os.ReadFile(file)
	if nil != err {
		return err
	}
	err = xml.Unmarshal(content, rss)
	if err != nil {
		return err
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
