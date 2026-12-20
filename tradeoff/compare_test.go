package tradeoff_test

import (
	"math"
	"slices"
	"testing"

	"github.com/gusgordon/ignav-go"
	"github.com/gusgordon/ignav-go/tradeoff"
)

func TestTiesAndBounds(t *testing.T) {
	result := ignav.SearchResult{
		Legs: []ignav.Route{{}, {}},
		Itineraries: []ignav.Itinerary{
			trip(462, 265, 315), trip(400, 300, 370), trip(415.5, 305, 325),
			trip(400, 298, 350), trip(430, 301, 340), trip(400, 300, 348),
			trip(438, 303, 327),
		},
	}
	result.Itineraries[3].Legs[1].Segments = []ignav.Segment{{DurationMinutes: 120}, {DurationMinutes: 132}}
	before := slices.Clone(result.Itineraries)
	want := tradeoff.Frontier{{Index: 3, Total: 400, Minutes: 648}, {Index: 2, Total: 415.5, Minutes: 630}, {Index: 0, Total: 462, Minutes: 580}}
	got := tradeoff.Compare(result, "USD")
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	for i, it := range result.Itineraries {
		if it.Price != before[i].Price || it.Legs[0].DurationMinutes != before[i].Legs[0].DurationMinutes {
			t.Fatal("result reordered")
		}
	}
	for _, p := range got {
		if x, ok := got.Fastest(p.Total); !ok || x != p {
			t.Fatal(x, ok)
		}
		if x, ok := got.Cheapest(p.Minutes); !ok || x != p {
			t.Fatal(x, ok)
		}
	}
	if x, ok := got.Fastest(415.49); !ok || x != want[0] {
		t.Fatal(x, ok)
	}
	if x, ok := got.Cheapest(629); !ok || x != want[2] {
		t.Fatal(x, ok)
	}
	for _, limit := range []float64{399.99, math.NaN()} {
		if _, ok := got.Fastest(limit); ok {
			t.Fatal(limit)
		}
	}
	if _, ok := got.Cheapest(579); ok {
		t.Fatal("no such flight")
	}
}

func TestUnusableInputs(t *testing.T) {
	input := []ignav.Itinerary{
		trip(80, 90), trip(80, 90), trip(80, 90), trip(80, 90), trip(80, 0), trip(80, -5),
		trip(80), trip(80, 90, 90), trip(0, 90), trip(-3, 90), trip(math.NaN(), 90), trip(math.Inf(1), 90),
	}
	input[0].Price.Status = "unverified"
	input[1].Price.Currency = "CAD"
	input[2].Legs[0].DurationMinutes = nil
	input[3].Legs[0].Segments = nil
	result := ignav.SearchResult{Legs: []ignav.Route{{}}, Itineraries: input}
	got := tradeoff.Compare(result, "USD")
	if len(got) != 0 {
		t.Fatal(got)
	}
	if _, ok := got.Fastest(99); ok {
		t.Fatal("empty frontier")
	}
	if _, ok := got.Cheapest(90); ok {
		t.Fatal("empty frontier")
	}
	if ca := tradeoff.Compare(result, "CAD"); len(ca) != 1 || ca[0].Index != 1 {
		t.Fatal(ca)
	}
	result.Legs = nil
	if len(tradeoff.Compare(result, "CAD")) != 0 {
		t.Fatal("no requested route")
	}
	result.Legs = []ignav.Route{{}, {}}
	result.Itineraries = []ignav.Itinerary{trip(80, math.MaxInt, 5)}
	if len(tradeoff.Compare(result, "USD")) != 0 {
		t.Fatal("overflow")
	}
}
