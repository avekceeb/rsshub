package models

import (
	"testing"
	"time"
)

func TestRfcDate(t *testing.T) {
	for _, v := range []struct {
		a string
		b string
	}{
		{"Sun, 12 Dec 2021 10:57:38 +0100", "Sun, 12 Dec 2021 10:57:38 +0100"},
		{"04 Sep 2025 20:47:00 -0300", "Thu, 04 Sep 2025 20:47:00 -0300"},
		{"Sun, 05 Dec 2021 18:48:21 GMT", "Sun, 05 Dec 2021 18:48:21 GMT"},
	} {
		tm := RfcFromString(v.a)
		got := tm.ToString()
		if got != v.b {
			t.Errorf("Expected <%s> Got <%s>", v.b, got)
		}
	}
}

func TestRfcDateDeltas(t *testing.T) {
	yesterday := RfcTime(time.Now().Add(-24*time.Hour - time.Hour))
	if yesterday.IsWithinNDays(1) {
		t.Errorf("%s should not be within 1 day", yesterday.ToString())
	}
	if !yesterday.IsWithinNDays(2) {
		t.Errorf("%s should be within 2 days", yesterday.ToString())
	}
	today := RfcTime(time.Now().Add(2 * time.Hour))
	if !today.IsWithinNDays(1) {
		t.Errorf("%s should be within 1 day", today.ToString())
	}
}
