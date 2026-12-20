package ignav

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	return f(r), nil
}

func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestFindTrip(t *testing.T) {
	ctx := context.Background()
	c, err := New("fixture-key")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		if r.URL.Scheme != "https" || r.URL.Host != "ignav.com" || r.Header.Get("X-Api-Key") != "fixture-key" {
			t.Fatal("unexpected host or auth")
		}
		if r.Method == "GET" && r.URL.Path == "/api/airports" {
			if r.URL.Query().Get("q") != "San José & area" || r.URL.Query().Get("limit") != "1" {
				t.Fatal(r.URL)
			}
			return response(200, `[{"code":"SJO","city":"San José","name":"Juan Santamaría","country":"Costa Rica"}]`)
		}
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("expected JSON POST")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		switch r.URL.Path {
		case "/api/fares/cheapest-dates":
			if body["stay_days"] != 0.0 || body["max_stops"] != 0.0 || body["origin"] != "SJO" {
				t.Fatal(body)
			}
			return response(200, `{"dates":[{"status":"no_price","price":null},{"departure_date":"2028-03-15","return_date":"2028-03-15","status":"priced","price":{"amount":325.75,"currency":"USD","status":"unverified"}}]}`)
		case "/api/fares/search":
			if body["return_date"] != "2028-03-15" || body["max_stops"] != 0.0 || body["allow_mixed_carriers"] != false {
				t.Fatal(body)
			}
			return response(200, `{"itineraries":[{"ignav_id":"chosen","price":{"amount":350,"currency":"USD"},"legs":[{"segments":[{"flight_number":"034","departure_airport":"SJO"}]},{"segments":[]}]}]}`)
		case "/api/fares/booking-links":
			if len(body) != 1 || body["ignav_id"] != "chosen" {
				t.Fatal(body)
			}
			return response(200, `{"itinerary":{"price":{"amount":359,"currency":"USD"}},"booking_options":[{"leg_indexes":[0],"links":[{"url":"https://example.com/out","specificity":"exact_flight"}]},{"leg_indexes":[1],"links":[{"url":"https://example.com/back","specificity":"search_results"}]}]}`)
		default:
			t.Fatalf("unexpected request %s", r.URL)
			return nil
		}
	})
	airports, err := c.Airports(ctx, "San José & area", 1)
	if err != nil || len(airports) != 1 {
		t.Fatal(airports, err)
	}
	zero := 0
	filters := Filters{MaxStops: &zero}
	calendar, err := c.CheapestDates(ctx, CalendarRequest{
		Origin: airports[0].Code, Destination: "PTY", DepartureDateRange: DateRange{"2028-03-14", "2028-03-15"},
		StayDays: &zero, Filters: filters,
	})
	if err != nil || len(calendar.Dates) != 2 || calendar.Dates[0].Price != nil || calendar.Dates[1].Price.Amount != 325.75 {
		t.Fatal(calendar, err)
	}
	day := calendar.Dates[1]
	mixed := false
	result, err := c.Search(ctx, SearchRequest{
		Origin: "SJO", Destination: "PTY", DepartureDate: day.DepartureDate, ReturnDate: day.ReturnDate,
		Filters: filters, AllowMixedCarriers: &mixed,
	})
	if err != nil || len(result.Itineraries) != 1 || result.Itineraries[0].Legs[0].Segments[0].FlightNumber != "034" {
		t.Fatal(result, err)
	}
	booking, err := c.BookingLinks(ctx, result.Itineraries[0].ID)
	if err != nil || booking.Itinerary.Price.Amount != 359 || len(booking.BookingOptions) != 2 {
		t.Fatal(booking, err)
	}
	back := booking.BookingOptions[1]
	if back.LegIndexes[0] != 1 || back.Links[0].Specificity != "search_results" {
		t.Fatal(back)
	}
}

func TestNoCredentialLeakOnRedirect(t *testing.T) {
	c, _ := New("test-secret")
	if strings.Contains(fmt.Sprintf("%+v %#v", c, c), "test-secret") {
		t.Fatal("key visible in logs")
	}
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		if r.URL.Host != "ignav.com" {
			t.Fatal("followed a redirect")
		}
		resp := response(307, "redirect")
		resp.Header.Set("Location", "https://example.org/")
		return resp
	})
	_, err := c.Airports(context.Background(), "London", 0)
	var failure *APIError
	if !errors.As(err, &failure) || failure.StatusCode != 307 {
		t.Fatal(err)
	}
}

func TestNoUsableLink(t *testing.T) {
	c, _ := New("fixture-key")
	requests := 0
	c.http.Transport = transport(func(*http.Request) *http.Response {
		requests++
		return response(404, `{"error":{"type":"not_found","code":"ignav_id_not_found","message":"No matching itinerary."}}`)
	})
	if _, err := c.BookingLinks(context.Background(), " "); err == nil || requests != 0 {
		t.Fatal("sent an empty ID")
	}
	_, err := c.BookingLinks(context.Background(), "expired")
	var failure *APIError
	if !errors.As(err, &failure) || failure.StatusCode != 404 || failure.Code != "ignav_id_not_found" || requests != 1 {
		t.Fatal(err)
	}
}
