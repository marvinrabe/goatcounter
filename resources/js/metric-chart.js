// The line chart below the totals, of the selected metric.

import Chart from 'chart.js/auto'

import {addDays, formatDate, formatMonth, parseDay} from './dates.js'
import {$1} from './dom.js'

const darkTheme = window.matchMedia('(prefers-color-scheme: dark)')

let chart = null

// Draw the chart, replacing the one that's there. The series is in the chart
// element's data-series, and the metric to show in its data-metric.
export function redrawMetricChart() {
	chart?.destroy()
	chart = null

	const el = $1('.totals .chart[data-series]'),
		canvas = el && $1('canvas', el)
	if (canvas)
		chart = draw(canvas, JSON.parse(el.dataset.series), el.dataset.metric)
}

// Redraw with the colours of the light or dark theme when it changes.
export function bindMetricChart() {
	darkTheme.addEventListener('change', redrawMetricChart)
	new MutationObserver(redrawMetricChart).
		observe(document.documentElement, {attributes: true, attributeFilter: ['class']})
}

function draw(canvas, series, metric) {
	const dark   = darkTheme.matches,
		points = series.points,
		prev   = series.prev || [],
		line   = dark ? '#f0abfc' : '#c026d3',
		fill   = dark ? 'rgba(240, 171, 252, .12)' : 'rgba(192, 38, 211, .10)',
		grid   = dark ? '#404040' : '#e2e8f0',
		muted  = dark ? '#a3a3a3' : '#94a3b8',
		counts = ['visitors', 'visits', 'pageviews'].includes(metric)

	return new Chart(canvas.getContext('2d'), {
		type: 'line',
		data: {
			labels: points.map((point) => pointLabel(point, series.group)),
			datasets: [{
				data: points.map((point) => point[metric]),
				borderColor: line,
				backgroundColor: fill,
				borderWidth: 1.25,
				fill: true,
				pointRadius: points.length <= 90 ? 2 : 0,
				pointHoverRadius: 3,
				pointHitRadius: 12,
				tension: 0,
			}, {
				// The previous period, for comparison.
				data: prev.map((point) => point[metric]),
				borderColor: muted,
				borderDash: [4, 4],
				borderWidth: 1,
				fill: false,
				pointRadius: 0,
				pointHoverRadius: 2,
				pointHitRadius: 12,
				tension: 0,
			}],
		},
		options: {
			responsive: true,
			maintainAspectRatio: false,
			animation: false,
			interaction: {mode: 'index', intersect: false},
			plugins: {
				legend: {display: false},
				tooltip: {
					displayColors: false,
					callbacks: {
						label: (item) => item.datasetIndex === 0
							? formatValue(metric, item.parsed.y)
							: `${formatValue(metric, item.parsed.y)} (${pointLabel(prev[item.dataIndex], series.group)})`,
					},
				},
			},
			scales: {
				x: {
					border: {display: false},
					grid: {display: false},
					ticks: {autoSkip: true, maxTicksLimit: 8, maxRotation: 0, color: muted},
				},
				y: {
					beginAtZero: true,
					max: metric === 'bounce_rate' ? 100 : undefined,
					border: {display: false},
					grid: {color: grid},
					ticks: {
						color: muted,
						precision: counts ? 0 : undefined,
						callback: (value) => formatTick(metric, value),
					},
				},
			},
		},
	})
}

// Label a point with the time it covers, which depends on the grouping.
function pointLabel(point, group) {
	const day = formatDate(point.day, {omitCurrentYear: true})
	switch (group) {
		case 'year':  return point.day.slice(0, 4)
		case 'month': return formatMonth(parseDay(point.day))
		case 'week':  return `${day} – ${formatDate(addDays(parseDay(point.day), 6), {omitCurrentYear: true})}`
		case 'hour':  return `${day} ${String(point.hour ?? 0).padStart(2, '0')}:00`
	}
	return day
}

// Format a value for the y-axis.
function formatTick(metric, value) {
	switch (metric) {
		case 'bounce_rate':     return `${value}%`
		case 'visit_duration':  return formatDuration(value, false)
		case 'views_per_visit': return Number(value).toFixed(1)
	}
	return formatCount(value)
}

// Format a value for the tooltip.
function formatValue(metric, value) {
	switch (metric) {
		case 'views_per_visit': return `${value.toFixed(2)} views per visit`
		case 'bounce_rate':     return `${value.toFixed(0)}% bounce rate`
		case 'visit_duration':  return `${formatDuration(value, true)} visit duration`
	}
	return `${formatCount(value)} ${metric}`
}

// Format a number of seconds as "1h 2m 3s"; the seconds are left out without
// includeSeconds, unless it's less than a minute.
function formatDuration(value, includeSeconds) {
	const seconds = Math.round(value),
		hours   = Math.floor(seconds / 3600),
		minutes = Math.floor((seconds % 3600) / 60),
		parts   = []
	if (hours)
		parts.push(`${hours}h`)
	if (minutes)
		parts.push(`${minutes}m`)
	if (includeSeconds || parts.length === 0)
		parts.push(`${seconds % 60}s`)
	return parts.join(' ')
}

// Format a count with a narrow space between the thousands, as the server
// does for the totals.
const countFormat = new Intl.NumberFormat('en', {maximumFractionDigits: 0, useGrouping: 'always'})
const formatCount = (n) => countFormat.format(n).replaceAll(',', ' ')
