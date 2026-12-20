# Ignav flight search for Go

Use Go to compare fares across flexible dates, find complete itineraries and retrieve checkout links after a traveler chooses a flight. The client uses the standard library and the [Ignav REST API](https://ignav.com/docs/api-reference).

[Go integration guides](https://docs.page/gusgordon/ignav-go) · [Package reference](https://pkg.go.dev/github.com/gusgordon/ignav-go)

## Search for a nonstop flight

In a Go 1.22+ module, run `go get github.com/gusgordon/ignav-go@v0.2.0`. Set `IGNAV_API_KEY` in your server environment using an [Ignav API key](https://ignav.com/docs/authentication). Save this as `main.go` and run `go run .` for one [metered search](https://ignav.com/pricing).

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/gusgordon/ignav-go"
)

func main() {
    client, err := ignav.New(os.Getenv("IGNAV_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }
    stops := 0
    result, err := client.Search(context.Background(), ignav.SearchRequest{
        Origin:        "SFO",
        Destination:   "JFK",
        DepartureDate: time.Now().UTC().AddDate(0, 0, 30).Format(time.DateOnly),
        Filters:       ignav.Filters{Adults: 2, MaxStops: &stops},
    })
    if err != nil {
        log.Fatal(err)
    }
    if len(result.Itineraries) == 0 {
        fmt.Println("No matching flights")
        return
    }
    for _, trip := range result.Itineraries {
        for _, leg := range trip.Legs {
            for _, flight := range leg.Segments {
                fmt.Printf("%s%s  %s to %s  %s\n", flight.MarketingCarrierCode,
                    flight.FlightNumber, flight.DepartureAirport, flight.ArrivalAirport,
                    flight.DepartureTimeLocal)
            }
        }
        fmt.Printf("Total for two %.2f %s (%s)\n", trip.Price.Amount, trip.Price.Currency, trip.Price.Status)
    }
}
```

A nil `MaxStops` lets the service choose. A pointer to zero requests nonstop flights. Add `ReturnDate` for a round trip. For an open jaw, such as New York to London and Paris back to New York, provide `Legs` instead of the top-level cities and dates.

## How much does a shorter trip cost?

[Try the calculator](https://gusgordon.github.io/ignav-go/) with four sample round trips or a saved search response. Move the extra budget from $24 to $25 to see when a 75-minute saving becomes affordable. Files stay in the browser.

Use [tradeoff](https://pkg.go.dev/github.com/gusgordon/ignav-go/tradeoff) to compare itineraries from a single search. In a [flight search app](https://ignav.com/docs/solutions/flight-search-apps), you can change a budget locally without making a new API call. For example, find the fastest option costing at most $435 for the entire party.

```go
// Import "github.com/gusgordon/ignav-go/tradeoff".
choices := tradeoff.Compare(result, "USD")
if best, ok := choices.Fastest(435); ok {
    trip := result.Itineraries[best.Index]
    fmt.Printf("%.2f USD for %d minutes of travel (%d legs)\n", best.Total, best.Minutes, len(trip.Legs))
}
```

The comparison requires a positive verified price and known [leg durations](https://ignav.com/docs/response-format). It includes layovers within each leg and excludes the gap between legs. For the cheapest trip taking at most 12 hours, use `choices.Cheapest(720)`. See the [worked round-trip example](https://docs.page/gusgordon/ignav-go/price-and-time).

## From a fare estimate to checkout

| Traveler needs | Go method | What to display |
| --- | --- | --- |
| A city or airport code | `Airports` | Show matches for the traveler to choose from. |
| The best day to leave | `CheapestDates` | Compare [up to 31 dates](https://ignav.com/docs/solutions/flight-price-calendar) in one request. Skip nil prices. |
| A specific itinerary | `Search` | Show the [complete trip](https://ignav.com/docs/search), party total, currency and verification status. |
| A way to book their choice | `BookingLinks` | Pass the selected `trip.ID` under the same account. Show one option from each purchase group. |

See the [calendar and open-jaw examples](example_test.go). Keep the same passenger counts, market and bags when moving from a calendar to a search. Estimates can change.

If the ID is empty, skip the lookup. If it returns 404, offer a fresh search. On success, check the returned itinerary again. Each group in `BookingOptions` is a separate purchase. `LegIndexes` points into the itinerary’s legs starting at zero. Links within a group are alternatives. A [checkout link](https://ignav.com/docs/booking-links) may open search results. Travelers verify the details and pay on the seller’s site.

## Test without credentials

Run `go test ./...` in this repository. The tests use an in-memory transport. They make no live API requests. Run `node --test test/compare.test.mjs` with Node 22 or newer to check the browser calculator.
