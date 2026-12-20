package ignav_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gusgordon/ignav-go"
)

// A week of possible departure dates for a seven-night trip takes one
// calendar request. Keep the earliest departure if estimates tie.
func ExampleClient_CheapestDates() {
	client, err := ignav.New(os.Getenv("IGNAV_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now().UTC().AddDate(0, 0, 30)
	stay := 7
	calendar, err := client.CheapestDates(context.Background(), ignav.CalendarRequest{
		Origin: "NYC", Destination: "LON", StayDays: &stay,
		DepartureDateRange: ignav.DateRange{
			Start: start.Format(time.DateOnly),
			End:   start.AddDate(0, 0, 6).Format(time.DateOnly),
		},
		Filters: ignav.Filters{Adults: 2, Market: "US"},
	})
	if err != nil {
		log.Fatal(err)
	}
	var best ignav.Day
	for _, day := range calendar.Dates {
		if day.Price != nil && (best.Price == nil || day.Price.Amount < best.Price.Amount) {
			best = day
		}
	}
	if best.Price == nil {
		fmt.Println("No priced dates")
		return
	}
	fmt.Printf("%s to %s, estimated total %.2f %s\n", best.DepartureDate, best.ReturnDate, best.Price.Amount, best.Price.Currency)
}

// Show the outbound and return airports for each open-jaw itinerary.
// The traveler arranges their own transfer from London to Paris.
func ExampleClient_Search() {
	client, err := ignav.New(os.Getenv("IGNAV_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now().UTC().AddDate(0, 0, 45)
	results, err := client.Search(context.Background(), ignav.SearchRequest{
		Legs: []ignav.Route{
			{Origin: "JFK", Destination: "LHR", DepartureDate: start.Format(time.DateOnly)},
			{Origin: "CDG", Destination: "JFK", DepartureDate: start.AddDate(0, 0, 10).Format(time.DateOnly)},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, itinerary := range results.Itineraries {
		for _, leg := range itinerary.Legs {
			for _, s := range leg.Segments {
				fmt.Printf("%s → %s at %s\n", s.DepartureAirport, s.ArrivalAirport, s.DepartureTimeLocal)
			}
		}
		p := itinerary.Price
		fmt.Printf("Total %.2f %s (%s)\n", p.Amount, p.Currency, p.Status)
	}
}
