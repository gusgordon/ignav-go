// Package ignav searches airports, fare calendars and complete itineraries
// with the [Ignav API]. Pass the ID of a selected itinerary to
// [Client.BookingLinks] for external checkout. No method purchases a ticket.
//
// Each method makes one HTTP request. Calls use the supplied context,
// a 60-second timeout and no automatic application-level retries.
// Use [errors.As] with [APIError] for non-2xx responses.
//
// [Ignav API]: https://ignav.com/docs/api-reference
package ignav

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client may be shared by multiple goroutines. Construct one with [New].
type Client struct {
	key  string
	http *http.Client
}

// New takes a server-side API key. It makes no network requests.
func New(apiKey string) (*Client, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" || strings.IndexFunc(key, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return nil, errors.New("ignav: missing or invalid API key")
	}
	return &Client{key: key, http: &http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (Client) String() string   { return "ignav.Client" }
func (Client) GoString() string { return "ignav.Client" }

// APIError describes an unsuccessful HTTP response. Code identifies the
// [API error] when Ignav returned structured JSON.
//
// [API error]: https://ignav.com/docs/errors
type APIError struct {
	StatusCode int    `json:"-"`
	Type       string `json:"type"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Field      string `json:"field"`
}

func (e *APIError) Error() string {
	return strings.TrimSpace(fmt.Sprintf("ignav: HTTP %d %s %s", e.StatusCode, e.Code, e.Message))
}

// Airports resolves a place name or IATA code. Set limit to 1–20 or 0 for the API default.
func (c *Client) Airports(ctx context.Context, query string, limit int) ([]Airport, error) {
	q := url.Values{"q": {query}}
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	return request[[]Airport](ctx, c, "airports?"+q.Encode(), nil)
}

// CheapestDates returns a [fare calendar] for 1–31 consecutive departures.
// Missing prices are nil. Search the chosen dates for current itineraries.
//
// [fare calendar]: https://ignav.com/docs/cheapest-dates
func (c *Client) CheapestDates(ctx context.Context, req CalendarRequest) (Calendar, error) {
	return request[Calendar](ctx, c, "fares/cheapest-dates", req)
}

// Search returns complete [itineraries] for a one-way, return, open-jaw or
// multi-city trip. An empty list is a successful search with no matches.
//
// [itineraries]: https://ignav.com/docs/search
func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResult, error) {
	return request[SearchResult](ctx, c, "fares/search", req)
}

// BookingLinks looks up the ID from a [Client.Search] result on this account.
// Choose one alternative per [purchase group]. A 404 means no usable link.
//
// [purchase group]: https://ignav.com/docs/booking-links
func (c *Client) BookingLinks(ctx context.Context, id string) (BookingResult, error) {
	if strings.TrimSpace(id) == "" {
		return BookingResult{}, errors.New("ignav: select an itinerary with an ID")
	}
	return request[BookingResult](ctx, c, "fares/booking-links", map[string]string{"ignav_id": id})
}

func request[T any](ctx context.Context, c *Client, path string, input any) (T, error) {
	var zero T
	method := http.MethodGet
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return zero, err
		}
		body = bytes.NewReader(data)
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://ignav.com/api/"+path, body)
	if err != nil {
		return zero, err
	}
	req.Header.Set("X-Api-Key", c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var failure struct {
			Error APIError `json:"error"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&failure); err != nil {
			return zero, &APIError{StatusCode: resp.StatusCode}
		}
		failure.Error.StatusCode = resp.StatusCode
		return zero, &failure.Error
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return zero, fmt.Errorf("ignav: decode response: %w", err)
	}
	return result, nil
}
