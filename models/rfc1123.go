package models

import (
	"database/sql/driver"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"time"
)

type RfcTime time.Time // type definition (not alias!)

func (t *RfcTime) IsWithinNDays(n int) bool {
	now := time.Now()
	nDaysBefore := now.Add(-24 * time.Duration(n) * time.Hour)
	return time.Time(*t).After(nDaysBefore)
}

func (t RfcTime) PlusMinusDays(n int) (RfcTime, RfcTime) {
	ts := time.Time(t)
	nDaysBefore := ts.Add(-24 * time.Duration(n) * time.Hour)
	nDaysAfter := ts.Add(24 * time.Duration(n) * time.Hour)
	return RfcTime(nDaysBefore), RfcTime(nDaysAfter)
}

func (t *RfcTime) IsZero() bool {
	return time.Time(*t).IsZero()
}

func (t *RfcTime) Format(f string) string {
	return time.Time(*t).Format(f)
}

func (t *RfcTime) ToString() string {
	return t.Format(time.RFC1123)
}

func (t *RfcTime) ToUrlString() string {
	return url.QueryEscape(t.Format(time.RFC1123))
}

func RfcFromString(s string) RfcTime {
	// try Mon, 19 Jun 2023 10:13:58 WAT
	t, err := time.Parse(time.RFC1123, s)
	// try Mon, 19 Jun 2023 10:13:58 +0100
	if err != nil {
		t, err = time.Parse(time.RFC1123Z, s)
	}
	// try non-standard (w/o day of week)
	if err != nil {
		t, err = time.Parse("02 Jan 2006 15:04:05 -0700", s)
	}
	if err != nil {
		return RfcTime{}
	}
	return RfcTime(t)
}

func (t RfcTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.ToString())
}

func (t *RfcTime) UnmarshalJSON(bytes []byte) error {
	var ts string
	err := json.Unmarshal(bytes, &ts)
	if err != nil {
		return err
	}
	*t = RfcFromString(ts)
	return nil
}

func (ct RfcTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(ct.ToString(), start)
}

func (ct *RfcTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		*ct = RfcTime{}
		return nil // silencing
	}
	*ct = RfcFromString(s)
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
