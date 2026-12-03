import assert from 'node:assert/strict'
import {test} from 'node:test'

import {addDays, daysInclusive, formatDate, formatDay, formatMonth, parseDay} from './dates.js'

test('parseDay is local midnight', () => {
	const d = parseDay('2026-08-02')
	assert.deepEqual([d.getFullYear(), d.getMonth(), d.getDate(), d.getHours()], [2026, 7, 2, 0])
	assert.equal(parseDay('2026-08').getDate(), 1)
	assert.ok(Number.isNaN(parseDay('nope').getTime()))
})

test('formatDay round-trips with parseDay', () => {
	for (const day of ['2026-01-01', '2026-08-02', '2026-12-31', '2024-02-29'])
		assert.equal(formatDay(parseDay(day)), day)
})

test('formatDate', () => {
	const today = parseDay('2026-12-03')
	assert.equal(formatDate('2026-08-02'), '2 Aug 2026')
	assert.equal(formatDate(parseDay('2026-08-02'), {omitCurrentYear: true, today}), '2 Aug')
	assert.equal(formatDate('2025-08-02', {omitCurrentYear: true, today}), '2 Aug 2025')
	assert.equal(formatMonth(parseDay('2026-08-02')), 'Aug 2026')
})

test('addDays crosses months and leaves its argument alone', () => {
	const d = parseDay('2026-01-30')
	assert.equal(formatDay(addDays(d, 3)), '2026-02-02')
	assert.equal(formatDay(addDays(d, -30)), '2025-12-31')
	assert.equal(formatDay(d), '2026-01-30')
})

test('daysInclusive', () => {
	assert.equal(daysInclusive(parseDay('2026-08-02'), parseDay('2026-08-02')), 1)
	assert.equal(daysInclusive(parseDay('2026-08-02'), parseDay('2026-08-08')), 7)
	// Across the European daylight-saving changes.
	assert.equal(daysInclusive(parseDay('2026-03-28'), parseDay('2026-03-30')), 3)
	assert.equal(daysInclusive(parseDay('2026-10-24'), parseDay('2026-10-26')), 3)
	assert.equal(daysInclusive(parseDay('2026-08-08'), parseDay('2026-08-02')), -5)
})
