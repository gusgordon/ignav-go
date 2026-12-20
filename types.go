package ignav

// Airport describes one matching airport.
type Airport struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// Filters are shared by calendar and exact searches. The defaults are one
// adult, economy and the US market. Use pointers when zero has meaning,
// for example MaxStops set to a pointer to 0 for nonstop flights.
type Filters struct {
	Market             string     `json:"market,omitempty"`
	Adults             int        `json:"adults,omitempty"`
	Children           int        `json:"children,omitempty"`
	InfantsInSeat      int        `json:"infants_in_seat,omitempty"`
	InfantsOnLap       int        `json:"infants_on_lap,omitempty"`
	CabinClass         string     `json:"cabin_class,omitempty"`
	CarryOnBags        int        `json:"carry_on_bags,omitempty"`
	CheckedBags        int        `json:"checked_bags,omitempty"`
	MaxPrice           *int       `json:"max_price,omitempty"`
	MaxStops           *int       `json:"max_stops,omitempty"`
	DepartureTimeRange *TimeRange `json:"departure_time_range,omitempty"`
	ReturnTimeRange    *TimeRange `json:"return_time_range,omitempty"`
}

// TimeRange limits local hours at departure and arrival.
type TimeRange struct {
	EarliestHour        *int `json:"earliest_hour,omitempty"`
	LatestHour          *int `json:"latest_hour,omitempty"`
	ArrivalEarliestHour *int `json:"arrival_earliest_hour,omitempty"`
	ArrivalLatestHour   *int `json:"arrival_latest_hour,omitempty"`
}

// DateRange includes both endpoints in YYYY-MM-DD format.
type DateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// CalendarRequest sets a date window and an optional trip length.
// A nil StayDays means one way. A pointer to zero means a same-day return.
type CalendarRequest struct {
	Origin             string    `json:"origin"`
	Destination        string    `json:"destination"`
	DepartureDateRange DateRange `json:"departure_date_range"`
	StayDays           *int      `json:"stay_days,omitempty"`
	Filters
}

// SearchRequest takes either Origin, Destination, DepartureDate and an
// optional ReturnDate, or 1–4 ordered Legs. Use YYYY-MM-DD for all dates.
// AllowMixedCarriers defaults to true. AllowThirdParty defaults to false.
type SearchRequest struct {
	Origin        string  `json:"origin,omitempty"`
	Destination   string  `json:"destination,omitempty"`
	DepartureDate string  `json:"departure_date,omitempty"`
	ReturnDate    string  `json:"return_date,omitempty"`
	Legs          []Route `json:"legs,omitempty"`
	Filters
	AirlinesInclude    []string `json:"airlines_include,omitempty"`
	AirlinesExclude    []string `json:"airlines_exclude,omitempty"`
	AllowMixedCarriers *bool    `json:"allow_mixed_carriers,omitempty"`
	AllowThirdParty    bool     `json:"allow_third_party,omitempty"`
}

// Route is one requested leg. Per-leg filters apply to explicit Legs only.
type Route struct {
	Origin             string     `json:"origin"`
	Destination        string     `json:"destination"`
	DepartureDate      string     `json:"departure_date"`
	MaxStops           *int       `json:"max_stops,omitempty"`
	DepartureTimeRange *TimeRange `json:"departure_time_range,omitempty"`
}

// Price is a quote for the whole party, in units of Currency.
// Status is "verified" or "unverified". Check final prices at checkout.
type Price struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

// Calendar holds one result per departure date, in chronological order.
type Calendar struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Dates       []Day  `json:"dates"`
	ObservedAt  string `json:"observed_at"`
}

// Day is an estimate. Price is nil when Status is "no_price".
type Day struct {
	DepartureDate string `json:"departure_date"`
	ReturnDate    string `json:"return_date"`
	Price         *Price `json:"price"`
	Status        string `json:"status"`
}

// SearchResult contains the requested routes and matching journeys.
// ObservedAt is the UTC retrieval timestamp, or empty if unknown.
type SearchResult struct {
	Legs        []Route     `json:"legs"`
	Itineraries []Itinerary `json:"itineraries"`
	ObservedAt  string      `json:"observed_at"`
}

// Itinerary describes a complete trip. ID is empty if no lookup is
// available or if this itinerary came from a booking link response.
type Itinerary struct {
	ID               string            `json:"ignav_id,omitempty"`
	Price            Price             `json:"price"`
	Legs             []Leg             `json:"legs"`
	CabinClass       string            `json:"cabin_class"`
	HasMixedCarriers *bool             `json:"has_mixed_carriers"`
	Bags             *BaggageAllowance `json:"bags"`
	BaggagePricing   *BaggagePricing   `json:"baggage_pricing"`
}

// Leg contains one or more flight segments in travel order.
type Leg struct {
	Carrier         string    `json:"carrier"`
	DurationMinutes *int      `json:"duration_minutes"`
	Segments        []Segment `json:"segments"`
}

// Segment is one flight. Optional strings are empty when unknown.
// Local timestamps reflect the time zone of the corresponding airport.
type Segment struct {
	MarketingCarrierCode string `json:"marketing_carrier_code"`
	FlightNumber         string `json:"flight_number"`
	OperatingCarrierName string `json:"operating_carrier_name"`
	DepartureAirport     string `json:"departure_airport"`
	DepartureTimeLocal   string `json:"departure_time_local"`
	DepartureTimezone    string `json:"departure_timezone"`
	DepartureTimeUTC     string `json:"departure_time_utc"`
	ArrivalAirport       string `json:"arrival_airport"`
	ArrivalTimeLocal     string `json:"arrival_time_local"`
	ArrivalTimezone      string `json:"arrival_timezone"`
	ArrivalTimeUTC       string `json:"arrival_time_utc"`
	DurationMinutes      int    `json:"duration_minutes"`
	Aircraft             string `json:"aircraft"`
}

// BaggageAllowance distinguishes unknown (nil) from zero bags.
type BaggageAllowance struct {
	CarryOn *int `json:"carry_on"`
	Checked *int `json:"checked"`
}

// BaggagePricing reports how the party's requested bags were priced.
type BaggagePricing struct {
	CarryOnBags int    `json:"carry_on_bags"`
	CheckedBags int    `json:"checked_bags"`
	Status      string `json:"status"`
}

// BookingResult includes the potentially refreshed itinerary and all
// purchases needed to cover it. Recheck this itinerary before checkout.
type BookingResult struct {
	Itinerary      Itinerary       `json:"itinerary"`
	BookingOptions []BookingOption `json:"booking_options"`
}

// BookingOption represents one required purchase. The zero-based indexes
// refer to the itinerary's legs. Links within a group are alternatives.
type BookingOption struct {
	LegIndexes []int         `json:"leg_indexes"`
	Links      []BookingLink `json:"links"`
}

// BookingLink opens a seller's site. Specificity may be "exact_flight",
// "search_results" or empty when flight selection is unknown.
type BookingLink struct {
	ProviderName   string          `json:"provider_name"`
	ProviderType   string          `json:"provider_type"`
	Specificity    string          `json:"specificity"`
	FareName       string          `json:"fare_name"`
	Price          *Price          `json:"price"`
	BaggagePricing *BaggagePricing `json:"baggage_pricing"`
	URL            string          `json:"url"`
}
