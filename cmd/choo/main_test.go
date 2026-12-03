package main

import (
	"testing"
	"time"
)

func TestParams(t *testing.T) {
	if got, _ := timeParam("9:05"); got != "0905" {
		t.Errorf("timeParam(9:05) = %q", got)
	}
	if _, err := timeParam("25:00"); err == nil {
		t.Error("timeParam(25:00) should fail")
	}
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, time.Local)
	for in, want := range map[string]string{
		"":         "",
		"20/12":    "201226", // today stays this year
		"24/12":    "241226",
		"3/1":      "030127", // already passed → next year
		"tomorrow": "211226",
	} {
		if got, _ := dateParam(in, now); got != want {
			t.Errorf("dateParam(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"blah", "29/2"} { // 2027 has no 29 Feb
		if _, err := dateParam(bad, now); err == nil {
			t.Errorf("dateParam(%q) should fail", bad)
		}
	}
	if got, _ := dateParam("29/2", now.AddDate(1, 0, 0)); got != "290228" {
		t.Errorf("dateParam(29/2) in Dec 2027 = %q, want 290228", got)
	}
}
