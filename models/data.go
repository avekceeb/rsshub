package models

import (
	"database/sql/driver"
	"encoding/xml"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// type definition (not alias!)
type RfcTime time.Time

func (ct RfcTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(time.Time(ct).Format(time.RFC1123), start)
}

func (ct *RfcTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		*ct = RfcTime{}
		return nil // silencing
	}
	t, err := time.Parse(time.RFC1123, s)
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
	Title       string    `xml:"title"`
	Description string    `xml:"description"`
	Link        string    `xml:"link"`
	Build       string    `xml:"lastBuildDate"`
	Lang        string    `xml:"language"`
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
