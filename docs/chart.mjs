import { units } from './compare.mjs'

const ns = 'http://www.w3.org/2000/svg'
const svg = document.getElementById('chart')
const tick = (n, compact) => (n / units).toLocaleString('en-US', {
  maximumFractionDigits: 4,
  notation: compact ? 'compact' : 'standard'
})

export function draw({rows,front,best,cap}, label, elapsed) {
  svg.replaceChildren()
  if (!best || !svg.clientWidth) return
  const width = svg.clientWidth
  const height = svg.clientHeight
  const top = 22, bottom = height - 32, right = width - 24
  const short = front.at(-1).minutes
  const long = Math.max(...rows.map(t => t.minutes))
  const low = front[0].price, high = Math.max(...rows.map(t => t.price))
  const span = Math.max(1, high - low)
  const duration = n => n > 59999 ? (n/60).toLocaleString('en-US',{notation:'compact'})+'h' : elapsed(n)
  const left = Math.min(width / 3, Math.max(57, duration(long).length * 7 + 14))
  const x = price => high === low ? (left+right)/2 : left + (right-left)*(price-low)/span
  const y = minutes => long === short ? (top+bottom)/2 : top + (bottom-top)*(long-minutes)/(long-short)
  const add = (tag,attrs,content='') => {
    const node = document.createElementNS(ns,tag)
    for (const [key,value] of Object.entries(attrs)) node.setAttribute(key,value)
    if (content) node.textContent = content
    svg.append(node)
    return node
  }
  const text = (x,y,value,anchor='middle',cls='') =>
    add('text',{x,y,'text-anchor':anchor,class:cls},value)
  const ceiling = cap >= high ? right+9 : x(cap)
  add('rect',{x:left-8,y:top-10,width:ceiling-left+8,height:bottom-top+20,class:'shade'})
  for (const n of new Set([short, Math.round((short+long)/2), long])) {
    add('line',{x1:left-8,y1:y(n),x2:right+9,y2:y(n),class:'grid'})
    text(left-13,y(n)+4,duration(n),'end')
  }
  const compact = high >= 1e5*units
  const ticks = high === low ? [low] : [low,high]
  const room = right-left
  if (room > 225 && high-low >= 2*units) ticks.splice(1,0,Math.round((low+high)/(2*units))*units)
  const tickLabels = ticks.map(n => tick(n, compact))
  const repeated = new Set(tickLabels).size < ticks.length
  for (const [i,n] of ticks.entries()) {
    const displayed = repeated ? (i === 0 ? 'Min' : i === ticks.length-1 ? 'Max' : '') : tickLabels[i]
    text(x(n),height-5,displayed,n === high && n !== low ? 'end' : 'middle')
  }
  if (cap < high) add('line',{x1:x(cap),y1:top-10,x2:x(cap),y2:bottom+10,class:'limit'})
  // A higher cap changes the fastest available trip only when it crosses a fare.
  const [base,...rest] = front
  const path = ['M',x(base.price),y(base.minutes)]
  for (const t of rest) path.push('H',x(t.price),'V',y(t.minutes))
  path.push('H',right+9)
  add('path',{class:'line',d:path.join(' ')})
  const efficient = new Set(front)
  function dot(t) {
    const cx=x(t.price), cy=y(t.minutes), selected=best===t
    if (selected) add('circle',{cx,cy,r:12,class:'halo'})
    const node=add('circle',{cx,cy,r:selected?8:rows.length>50?3.5:6,
      class:selected?'dot chosen':efficient.has(t)?'dot trade':'dot'})
    const title=document.createElementNS(ns,'title')
    title.textContent = 'Trip '+label(t)+' · '+tick(t.price,false)+' '+t.currency+' · '+elapsed(t.minutes)
    node.append(title)
  }
  for (const t of rows) if (!efficient.has(t)) dot(t)
  for (const t of front) if (t!==best) dot(t)
  dot(best)
  const labeled = []
  for (const t of rows.length <= 10 ? [best,...rows.filter(t=>t!==best)] : [best]) {
    const cx=x(t.price), cy=y(t.minutes)
    const rightSide = cx < right-40
    const tx=cx+(rightSide?14:-14)
    const anchor=rightSide?'start':'end'
    const center=tx+(rightSide?1:-1)*String(label(t)).length*4
    if (labeled.some(([a,b]) => Math.abs(a-center)<32 && Math.abs(b-cy)<17)) continue
    if (rows.some(o=>o!==t && Math.abs(x(o.price)-center)<14 && Math.abs(y(o.minutes)-cy)<15)) continue
    text(tx,cy+4,label(t),anchor,'dotLabel')
    labeled.push([center,cy])
  }
}
