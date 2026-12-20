import { readSearch, compare, units } from './compare.mjs'
import { example } from './example.mjs'
import { draw } from './chart.mjs'

const byId = id => document.getElementById(id)
const text = (id, value) => { byId(id).textContent = value }
const budget = byId('budget'), hour = byId('hour'), currency = byId('currency')
const fmt = n => n.toLocaleString('en-US', {maximumFractionDigits:4})
const elapsed = n => (n >= 60 ? Math.floor(n/60)+'h' : '') +
  (n%60 ? (n >= 60 ? ' ' : '') + n%60 + 'm' : '')
const cash = n => currency.value === 'USD' ? '$'+fmt(n/units) : fmt(n/units)+' '+currency.value
const bump = (t,base) => Math.ceil((t.price-base.price)/units)
const label = t => demo ? 'ABCD'[t.i] : String(t.i+1)
const slots = 50
let demo, search, choice, shown

function refreshTable() {
  const {rows, front, cap, base, best} = choice
  const eligible = new Set(front)
  const pairs = new Set(front.map(t => t.price + '/' + t.minutes))
  byId('rows').replaceChildren()
  for (const t of rows.slice(0,shown)) {
    const tr = document.createElement('tr')
    if (t === best) tr.className = 'selected'
    const tie = pairs.has(t.price + '/' + t.minutes)
    let status = 'Lower fare is as fast or faster'
    if (t === best) status = best === base ? 'Best fit · cheapest' : 'Best fit'
    else if (t === base) status = 'Cheapest'
    else if (t.price > cap) status = cash(t.price-cap)+' over budget'
    else if (eligible.has(t)) status = elapsed(base.minutes - t.minutes)+' saved'
    else if (tie) status = 'Same fare and time'
    else if (front.some(o=>o.price===t.price)) status = 'Same fare, longer'
    else if (t.minutes > base.minutes) status = 'Costs more, takes longer'
    const values = [label(t), t.departure || 'Unknown', cash(t.price), elapsed(t.minutes),
      t.durations.map(elapsed).join(' + '), t.stops, status]
    values.forEach((v,i) => {
      const td = document.createElement(i === 0 ? 'th' : 'td')
      if (i === 0) td.scope = 'row'
      td.textContent = v
      tr.append(td)
    })
    byId('rows').append(tr)
  }
  byId('more').hidden = shown >= rows.length
  document.querySelector('.scroll').hidden = !rows.length
}

function render() {
  const extra = Number(budget.value)
  choice = compare(search, currency.value, Number(hour.value), extra)
  const {rows, base, best, cap, hourFaster, next, front, early, other, excluded} = choice
  text('extra',currency.value ? cash(extra * units) : '—')
  budget.setAttribute('aria-valuetext',byId('extra').textContent)
  budget.disabled = !base
  byId('goal').disabled = !hourFaster
  byId('fastest').disabled = !base
  byId('goal').title = hourFaster ? 'Allow '+cash(bump(hourFaster,base)*units)+' extra' : 'No qualifying trip saves an hour'
  text('baseline', base ? cash(base.price)+' cheapest + '+cash(extra*units)+' extra = '+cash(cap)+' limit.' : 'No comparable starting fare.')
  const coverage = [rows.length+' of '+search.count+' trips compared']
  if (excluded) coverage.push(excluded+' invalid, unverified or incomplete')
  if (other) coverage.push(other+' in another currency')
  if (early) coverage.push(early+' outside the window or missing a departure time')
  text('coverage',coverage.join(' · '))
  document.querySelector('figure').hidden = !base
  if (base) {
    const saved = base.minutes-best.minutes
    const paid = best.price-base.price
    text('pick','Fastest within budget · Trip '+label(best))
    text('headline', saved ? 'Save '+elapsed(saved)+' for '+cash(paid) : 'Keep the '+cash(base.price)+' fare')
    const costPerHour = saved ? Math.round((paid / units) * 6000 / saved)/100 : 0
    let detail = cash(best.price)+' total · '+elapsed(best.minutes)+' travel'
    if (best.departure) detail += ' · '+best.departure+' departure'
    if (saved) detail += ' · ≈ '+cash(costPerHour*units)+'/hour saved'
    text('detail',detail)
    let note = 'The cheapest trip is also the shortest in this selection.'
    if (next) {
      note = 'Trip '+label(next)+' saves '+(saved?'another ':'')+elapsed(best.minutes-next.minutes)+
        ' for '+cash(next.price-best.price)+' more than '+label(best)+'. It’s '+cash(next.price-cap)+' above your limit.'
    } else if (saved) note = 'No higher fare in this selection buys a shorter trip.'
    if (rows.length === 1) note = 'Only one eligible trip. There is no second option to compare.'
    if (!hourFaster && front.length > 1) note += ' None saves a full hour.'
    text('note',note)
    text('cap','Budget limit '+cash(cap))
    text('axis','Total fare in '+currency.value+' →')
    draw(choice,label,elapsed)
  } else {
    text('pick','Nothing to compare')
    text('headline',early ? 'Try an earlier departure' : 'No eligible trips')
    text('detail',early ? 'None of these flights leaves in your window.' : 'The search needs a verified price and an elapsed time for every leg.')
    text('note',early ? 'Choose “Any time” to bring back flights with earlier or unknown departure times.' : 'Try another saved search, or return to the sample.')
  }
  refreshTable()
}

function setMarket(extra=25) {
  const prices = search.options.filter(t=>t.currency===currency.value).map(t=>t.price)
  const range = prices.length ? Math.ceil((Math.max(...prices) - Math.min(...prices))/units) : 0
  budget.max = String(Math.max(100,range))
  budget.value = String(extra)
  text('min',currency.value ? cash(0) : '')
  text('max',currency.value ? cash(Number(budget.max)*units) : '')
  shown=slots
  render()
}

function load(data,sample=false) {
  search = readSearch(data)
  demo = sample
  text('route',search.route)
  text('source',sample ? '4 synthetic round trips' : 'Saved response · '+search.count+' trips')
  text('problem','')
  currency.replaceChildren(...search.currencies.map(c => new Option(c,c)))
  byId('markets').hidden = search.currencies.length < 2
  byId('restore').hidden = sample
  byId('share').hidden = !sample
  const params = new URLSearchParams(sample ? location.hash.slice(1) : '')
  hour.value = /^(?:[1-9]|1\d|2[0-3])$/.test(params.get('hour')) ? params.get('hour') : '0'
  const extra = params.get('extra')
  setMarket(/^\d{1,3}$/.test(extra) ? Number(extra) : 25)
}

for (let h=1;h<24;h++) hour.add(new Option(String(h).padStart(2,'0')+':00',String(h)))
budget.oninput = render
hour.onchange = () => { shown=slots; render() }
currency.onchange = () => setMarket()
byId('goal').onclick = () => { budget.value = bump(choice.hourFaster,choice.base); render() }
byId('fastest').onclick = () => { budget.value = bump(choice.front.at(-1),choice.base); render() }
byId('more').onclick = () => { shown+=slots;refreshTable() }
byId('sample').onclick = () => {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([JSON.stringify(example,null,2)+'\n'],{type:'application/json'}))
  link.download = 'example-round-trips.json'
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href),1000)
}
byId('share').onclick = async () => {
  const url = new URL(location.pathname,location.origin)
  url.hash = new URLSearchParams({extra:budget.value,hour:hour.value})
  try {
    await navigator.clipboard.writeText(url.toString())
    text('share','Copied')
    setTimeout(()=>text('share','Copy example link'),1800)
  } catch {
    window.prompt('Copy this example link',url)
  }
}
byId('restore').onclick = () => load(example,true)
byId('file').onchange = async event => {
  const input = event.currentTarget
  const file = input.files[0]
  if (!file) return
  input.disabled = true
  try {
    if (file.size > 8*1024*1024) throw new Error('Choose a JSON file smaller than 8 MiB.')
    load(JSON.parse(await file.text()))
    document.querySelector('.board').scrollIntoView()
  } catch (error) {
    const message = error instanceof SyntaxError ? 'The file is not valid JSON.' : error.message
    text('problem',message+' Current comparison unchanged.')
  } finally {
    input.value = ''
    input.disabled = false
  }
}

load(example,true)
new ResizeObserver(() => draw(choice,label,elapsed)).observe(byId('chart'))
