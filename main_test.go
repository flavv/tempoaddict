package main

import (
	"testing"
	"time"
)

func TestComputeAverages(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	today := time.Date(2026, 1, 10, 0, 0, 0, 0, loc)
	at := func(day, hour int) int64 {
		return time.Date(2026, 1, day, hour, 0, 0, 0, loc).Unix()
	}

	var f forecast
	f.Hourly.Time = []int64{
		at(10, 12),
		at(11, 5),
		at(11, 6),
		at(11, 12),
		at(11, 22),
		at(11, 23),
		at(15, 6),
		at(16, 12),
	}
	f.Hourly.Temperature = []float64{99, 99, 10, 20, 30, 99, 40, 99}

	got := computeAverages(f, city{Name: "Paris"}, loc, today)
	if len(got) != 2 {
		t.Fatalf("expected 2 averages, got %d", len(got))
	}
	if got[0].Date != "2026-01-11" || got[0].Temp != 20 {
		t.Errorf("unexpected first average: %+v", got[0])
	}
	if got[1].Date != "2026-01-15" || got[1].Temp != 40 {
		t.Errorf("unexpected second average: %+v", got[1])
	}
}
