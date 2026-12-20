package tradeoff_test

import (
	"fmt"

	"github.com/gusgordon/ignav-go"
	"github.com/gusgordon/ignav-go/tradeoff"
)

// Only the fields used for the comparison are populated here.
func trip(total float64, minutes ...int) ignav.Itinerary {
	t := ignav.Itinerary{Price: ignav.Price{Amount: total, Currency: "USD", Status: "verified"}}
	for _, m := range minutes {
		t.Legs = append(t.Legs, ignav.Leg{DurationMinutes: &m, Segments: []ignav.Segment{{}}})
	}
	return t
}

// These synthetic round trips have two legs each. The quoted total covers
// the whole party. The third trip costs $25 more and saves 75 minutes.
func ExampleCompare() {
	result := ignav.SearchResult{
		Legs: []ignav.Route{{Origin: "SFO", Destination: "JFK"}, {Origin: "JFK", Destination: "SFO"}},
		Itineraries: []ignav.Itinerary{
			trip(410, 390, 450),
			trip(430, 420, 440),
			trip(435, 345, 420),
			trip(486, 330, 390),
		},
	}
	choices := tradeoff.Compare(result, "USD")
	if p, ok := choices.Fastest(435); ok {
		fmt.Printf("Trip %d takes %d minutes.\n", p.Index+1, p.Minutes)
	}
	if p, ok := choices.Cheapest(12 * 60); ok {
		fmt.Printf("Twelve hours or less costs $%.2f.\n", p.Total)
	}
	// Output:
	// Trip 3 takes 765 minutes.
	// Twelve hours or less costs $486.00.
}
