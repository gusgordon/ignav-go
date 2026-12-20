// Synthetic nonstop round trips. In April New York is three hours ahead of San Francisco.
const outbound = {origin: 'SFO', destination: 'JFK', departure_date: '2027-04-14'}
const inbound = {origin: 'JFK', destination: 'SFO', departure_date: '2027-04-20'}

function leg(route, departure, arrival, minutes) {
  return {
    duration_minutes: minutes,
    segments: [{
      marketing_carrier_code: null,
      flight_number: null,
      operating_carrier_name: null,
      departure_airport: route.origin,
      departure_time_local: route.departure_date + 'T' + departure + ':00',
      departure_timezone: null,
      departure_time_utc: null,
      arrival_airport: route.destination,
      arrival_time_local: route.departure_date + 'T' + arrival + ':00',
      arrival_timezone: null,
      arrival_time_utc: null,
      duration_minutes: minutes,
      aircraft: null
    }]
  }
}

function trip(amount, there, back) {
  return {
    price: {amount, currency: 'USD', status: 'verified'},
    legs: [leg(outbound, ...there), leg(inbound, ...back)]
  }
}

export const example = {
  legs: [outbound, inbound],
  observed_at: null,
  itineraries: [
    trip(410, ['08:00', '17:30', 390], ['14:00', '18:30', 450]),
    trip(430, ['11:30', '21:30', 420], ['14:20', '18:40', 440]),
    trip(435, ['06:10', '14:55', 345], ['14:00', '18:00', 420]),
    trip(486, ['13:00', '21:30', 330], ['15:00', '18:30', 390])
  ]
}
