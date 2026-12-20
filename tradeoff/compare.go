// Package tradeoff compares price and travel time in one [Ignav search].
// It makes no network calls. Use [search filters] for requirements such as
// local departure windows, bags and stops before comparing the results.
//
// [Ignav search]: https://ignav.com/docs/search
// [search filters]: https://ignav.com/docs/filtering
package tradeoff

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/gusgordon/ignav-go"
)

// Option identifies an itinerary in the original search response.
type Option struct {
	Index   int     // Zero-based index in SearchResult.Itineraries.
	Total   float64 // Price for everyone in the search, in the requested currency.
	Minutes int     // Sum of elapsed leg times, including connections within legs.
}

// Frontier is the set of price and time tradeoffs returned by [Compare].
// Totals strictly increase and minutes strictly decrease. Preserve this order
// when using [Frontier.Fastest] or [Frontier.Cheapest].
type Frontier []Option

// Compare keeps an option only if spending less would mean a longer trip.
// For one price it keeps the fastest trip. When price and duration both
// tie, it keeps the first result. The input order and values are unchanged.
//
// Pass the three-letter currency of the [pricing market]. The comparison
// requires a positive finite verified total in that currency and a positive
// [elapsed time] for every requested leg. Each leg must have segments.
// Time between requested legs, such as days spent at a destination, is
// excluded. If nothing qualifies, Compare returns an empty frontier.
//
// [pricing market]: https://ignav.com/docs/markets
// [elapsed time]: https://ignav.com/docs/response-format
func Compare(result ignav.SearchResult, currency string) Frontier {
	if len(result.Legs) == 0 || len(currency) != 3 {
		return nil
	}
	var options Frontier
	for i, trip := range result.Itineraries {
		p := trip.Price
		if p.Currency != currency || p.Status != "verified" || !(p.Amount > 0 && p.Amount <= math.MaxFloat64) {
			continue
		}
		if len(trip.Legs) != len(result.Legs) {
			continue
		}
		if minutes := elapsed(trip.Legs); minutes > 0 {
			options = append(options, Option{i, p.Amount, minutes})
		}
	}
	slices.SortFunc(options, func(a, b Option) int {
		return cmp.Or(
			cmp.Compare(a.Total, b.Total),
			cmp.Compare(a.Minutes, b.Minutes),
			cmp.Compare(a.Index, b.Index),
		)
	})
	front := options[:0]
	for _, choice := range options {
		if len(front) == 0 || choice.Minutes < front[len(front)-1].Minutes {
			front = append(front, choice)
		}
	}
	return front
}

func elapsed(legs []ignav.Leg) int {
	total := 0
	for _, leg := range legs {
		m := leg.DurationMinutes
		if len(leg.Segments) == 0 || m == nil || *m <= 0 || *m > math.MaxInt-total {
			return 0
		}
		total += *m
	}
	return total
}

// Fastest returns the shortest trip costing at most maxTotal for the party.
// The limit is an absolute total in the same currency as [Compare].
// It returns false if no trip fits.
func (f Frontier) Fastest(maxTotal float64) (Option, bool) {
	i := sort.Search(len(f), func(i int) bool { return f[i].Total > maxTotal || math.IsNaN(maxTotal) })
	if i == 0 {
		return Option{}, false
	}
	return f[i-1], true
}

// Cheapest returns the lowest total for a trip taking at most maxMinutes
// across all legs. It returns false if no trip fits.
func (f Frontier) Cheapest(maxMinutes int) (Option, bool) {
	i := sort.Search(len(f), func(i int) bool { return f[i].Minutes <= maxMinutes })
	if i == len(f) {
		return Option{}, false
	}
	return f[i], true
}
