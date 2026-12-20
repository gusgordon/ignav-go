import test from 'node:test'
import assert from 'node:assert/strict'
import { compare, readSearch, units } from '../docs/compare.mjs'
import { example } from '../docs/example.mjs'

const sample = readSearch(example)

test('the cheapest way to save an hour and the fastest trip have different budgets', () => {
  const result = compare(sample, 'USD', 0, 25)
  assert.deepEqual(result.front.map(t => t.i), [0, 2, 3])
  assert.equal(result.base.minutes - result.best.minutes, 75)
  assert.equal(result.hourFaster.price, 435 * units)
  assert.equal(result.best, result.hourFaster)
  assert.equal(compare(sample, 'USD', 0, 24).best.i, 0)
  assert.equal(compare(sample, 'USD', 0, 76).best.i, 3)
})

test('departure filters can change the baseline or remove all options', () => {
  const result = compare(sample, 'USD', 10, 56)
  assert.equal(result.base.i, 1)
  assert.equal(result.best.i, 3)
  assert.equal(result.early, 2)
  assert.equal(compare(sample, 'USD', 14, 100).best, undefined)
})

test('missing duration, unverified fare, second currency and an exact tie', () => {
  const data = structuredClone(example)
  data.itineraries[1].price.status = 'unverified'
  data.itineraries[2].legs[1].duration_minutes = null
  data.itineraries[3].price.currency = 'CAD'
  data.itineraries.push(data.itineraries[0])
  const result = compare(readSearch(data), 'USD', 0, 100)
  assert.equal(result.excluded, 2)
  assert.equal(result.other, 1)
  assert.equal(result.rows.length, 2)
  assert.deepEqual(result.front.map(t => t.i), [0])
})

test('keep fare precision at the budget boundary and discard booking identifiers', () => {
  const data = structuredClone(example)
  data.itineraries[0].price.amount = 410.03
  data.itineraries[0].ignav_id = 'example-only'
  data.itineraries[2].price.amount = 435.03
  const local = readSearch(data)
  assert.ok(!JSON.stringify(local).includes('example-only'))
  assert.equal(compare(local, 'USD', 0, 25).best.i, 2)
  data.itineraries[2].price.amount += .01
  assert.equal(compare(readSearch(data), 'USD', 0, 25).best.i, 0)
})
