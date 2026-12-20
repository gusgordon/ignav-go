// Use fixed-point amounts internally so a price on the budget boundary stays in.
export const units = 10_000
const code = value => typeof value === 'string' && /^[A-Z]{3}$/.test(value)
const validMinutes = value => Number.isSafeInteger(value) && value > 0

function readOption(trip, i, expectedLegs) {
  const p = trip?.price
  if (p?.status !== 'verified' || !code(p.currency) || !Number.isFinite(p.amount)) return null
  const price = Math.round(p.amount * units)
  if (price <= 0 || price > 1e14 || price / units !== p.amount) return null
  if (!Array.isArray(trip.legs) || trip.legs.length !== expectedLegs) return null
  for (const leg of trip.legs) {
    if (!validMinutes(leg?.duration_minutes) || !Array.isArray(leg.segments) || !leg.segments.length) return null
    if (!leg.segments.every(segment => segment && typeof segment === 'object' && !Array.isArray(segment))) return null
  }
  const durations = trip.legs.map(leg => leg.duration_minutes)
  const minutes = durations.reduce((a,b) => a+b, 0)
  if (!validMinutes(minutes)) return null
  const time = trip.legs[0].segments[0].departure_time_local
  const clock = typeof time === 'string' && time.match(/^\d{4}-\d{2}-\d{2}T((?:[01]\d|2[0-3]):[0-5]\d)(?=[:.+Z-]|$)/)
  return {
    i, currency: p.currency, price, minutes, durations,
    departure: clock ? clock[1] : null,
    stops: trip.legs.reduce((a,leg) => a + leg.segments.length - 1, 0)
  }
}

// Only return what the comparison uses. Never retain lookup IDs or the source document.
export function readSearch(result) {
  if (!Array.isArray(result?.legs) || !Array.isArray(result.itineraries) ||
      result.legs.length < 1 || result.legs.length > 4 ||
      !result.legs.every(leg => code(leg?.origin) && code(leg?.destination))) {
    throw new Error('Choose a JSON response from /api/fares/search with legs and itineraries.')
  }
  if (result.itineraries.length > 5000) throw new Error('Choose a response with up to 5,000 itineraries.')
  const options = result.itineraries.map((t,i) => readOption(t, i, result.legs.length)).filter(Boolean)
  const currencies = [...new Set(options.map(t => t.currency))]
  const segments = result.legs.map(l => l.origin + ' → ' + l.destination)
  const [a,b] = result.legs
  const roundTrip = segments.length === 2 && a.origin === b.destination && a.destination === b.origin
  return {
    route: roundTrip ? a.origin + ' ⇄ ' + a.destination : segments.join('  /  '),
    count: result.itineraries.length, currencies, options
  }
}

export function compare(search, currency, hour, extra) {
  const all = search.options.filter(t => t.currency === currency)
  const rows = all.filter(t => !hour || (t.departure && Number(t.departure.slice(0,2)) >= hour))
  const ordered = rows.toSorted((a,b) => a.price - b.price || a.minutes - b.minutes || a.i - b.i)
  const front = []
  for (const t of ordered) {
    if (!front.length || t.minutes < front.at(-1).minutes) front.push(t)
  }
  const base = front[0]
  const cap = base ? base.price + extra * units : 0
  const best = front.findLast(t => t.price <= cap)
  const next = front.find(t => t.price > cap)
  const hourFaster = front.find(t => t.minutes <= base.minutes - 60)
  return {rows, front, base, cap, best, next, hourFaster,
    excluded: search.count - search.options.length,
    other: search.options.length - all.length, early: all.length - rows.length}
}
