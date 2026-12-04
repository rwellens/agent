package main

import (
	"strings"
	"testing"
	"time"
)

func date(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestEasterSunday(t *testing.T) {
	cases := map[int]string{
		2024: "2024-03-31",
		2025: "2025-04-20",
		2026: "2026-04-05",
		2027: "2027-03-28",
		2038: "2038-04-25", // latest possible date
		2285: "2285-03-22", // earliest possible date
	}
	for year, want := range cases {
		if got := easterSunday(year).Format("2006-01-02"); got != want {
			t.Errorf("easterSunday(%d) = %s, want %s", year, got, want)
		}
	}
}

func TestHoliday(t *testing.T) {
	cases := map[string]string{
		"2026-04-06": "Lundi de Pâques",
		"2026-05-14": "Ascension",
		"2026-05-25": "Lundi de Pentecôte",
		"2026-07-21": "Fête nationale",
		"2026-09-27": "Fête de la Fédération Wallonie-Bruxelles",
		"2026-11-11": "Armistice",
		"2026-12-04": "",
	}
	for d, want := range cases {
		if got := holiday(date(d)); got != want {
			t.Errorf("holiday(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestDayOffBridges(t *testing.T) {
	if !strings.HasPrefix(dayOff(date("2027-05-07")), "Pont") {
		t.Error("Friday after Ascension 2027 should be a bridge")
	}
	if dayOff(date("2026-12-04")) != "" {
		t.Error("an ordinary Friday is (theoretically) a working day")
	}
	if dayOff(date("2026-12-05")) == "" {
		t.Error("Saturday should be off")
	}
}

func TestETASkipsHolidays(t *testing.T) {
	// 25/12/2026 and 01/01/2027 are Fridays: the ETA jumps over both.
	if got := eta(date("2026-12-14")); !strings.Contains(got, "08/01/2027") {
		t.Errorf("eta = %q, want 08/01/2027", got)
	}
}

func TestExcuseIsStableWithinADay(t *testing.T) {
	d := date("2026-12-08")
	if excuseOfTheDay(d) != excuseOfTheDay(d) {
		t.Error("same day, same excuse: credibility depends on it")
	}
}
