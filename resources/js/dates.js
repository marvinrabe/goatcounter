// Calendar days in the browser's timezone. On the wire and in the date inputs
// a day is "2026-08-02".

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const MS_PER_DAY = 24 * 60 * 60 * 1000

// Get the Date for local midnight of a day. new Date(day) is midnight UTC
// instead, which is the day before in the timezones west of it.
export function parseDay(day) {
	const [year, month = 1, date = 1] = day.split('-').map(Number)
	return new Date(year, month - 1, date)
}

// Format a Date as "2026-08-02".
export function formatDay(date) {
	const pad = (n) => String(n).padStart(2, '0')
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

// Format a Date or day as "2 Aug 2026"; with omitCurrentYear as "2 Aug" if
// it's in the current year.
export function formatDate(date, {omitCurrentYear = false, today = new Date()} = {}) {
	if (typeof date === 'string')
		date = parseDay(date)
	const dayMonth = `${date.getDate()} ${MONTHS[date.getMonth()]}`
	if (omitCurrentYear && date.getFullYear() === today.getFullYear())
		return dayMonth
	return `${dayMonth} ${date.getFullYear()}`
}

// Format a Date as "Aug 2026".
export const formatMonth = (date) => `${MONTHS[date.getMonth()]} ${date.getFullYear()}`

// Get the Date n days after date, or before it if n is negative.
export function addDays(date, n) {
	const moved = new Date(date)
	moved.setDate(moved.getDate() + n)
	return moved
}

// Count the calendar days from start to end, including both. Counting in UTC
// keeps days of 23 or 25 hours, around a daylight-saving change, at one day.
export function daysInclusive(start, end) {
	const utc = (d) => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())
	return (utc(end) - utc(start)) / MS_PER_DAY + 1
}
