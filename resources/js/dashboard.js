// The dashboard page: the period form, the path filter, and the widgets.

import {addDays, daysInclusive, formatDay, parseDay} from './dates.js'
import {$$, $1, delegate, on, parseHTML} from './dom.js'
import {filterPattern} from './filter.js'
import {bindMetricChart, redrawMetricChart} from './metric-chart.js'

const WIDGET_URL = '/load-widget'

export function initDashboard() {
	bindSiteSelector()
	bindTrackingCode()
	bindPeriodForm()
	bindFilter()
	bindWidgets()
	bindMetricChart()
	initWidgets()
}

// Loading data

// The site, period, filter, and grouping the dashboard shows.
const selection = () => ({
	'site':         $1('#site-selector').value,
	'period-start': $1('#period-start').value,
	'period-end':   $1('#period-end').value,
	'filter':       $1('#filter-paths').value,
	'group':        $1('#hl-group').value,
})

// The number of visits in the selection.
const totalVisits = () => $1('#dash-total')?.textContent || ''

// Get JSON from url for the selection and params. A failure is logged and
// gives null. A failed reload is also shown, as the page is then out of date;
// a widget just keeps the rows it has.
async function load(url, params) {
	const query = new URLSearchParams({...selection(), ...params})
	try {
		const response = await fetch(`${url}?${query}`)
		if (!response.ok)
			throw new Error(`${response.status} ${response.statusText}`)
		return await response.json()
	} catch (err) {
		const message = `Could not load ${url}: ${err.message}`
		console.error(message)
		if (url !== WIDGET_URL)
			alert(message)
		return null
	}
}

// Run task unless el is already running one, and pulse el while it runs.
// Clicking "Show more" twice then doesn't load the same rows twice.
async function whileBusy(el, task) {
	if (el.dataset.busy)
		return
	el.dataset.busy = '1'
	el.classList.add('animate-pulse')
	try {
		await task()
	} finally {
		delete el.dataset.busy
		el.classList.remove('animate-pulse')
	}
}

// Replace all widgets with those for the selection. Only the last of several
// reloads is shown, also if an earlier one finishes after it.
let lastReload = 0
async function reloadDashboard() {
	const reload = ++lastReload,
		data   = await load('/', {reload: 't'})
	if (!data || reload !== lastReload)
		return

	$1('#dash-timerange').innerHTML = data.timerange
	$1('#dash-total').textContent = data.total
	for (const widget of $$('.widget', parseHTML(data.widgets)))
		$1(`.widget[data-widget="${widget.dataset.widget}"]`)?.replaceWith(widget)
	initWidgets()
}

// The query string

// Set query parameters in the address bar, leaving the others alone; null
// removes one. With push it's a new history entry.
function setQuery(params, {push = false} = {}) {
	const query = new URLSearchParams(location.search)
	for (const [name, value] of Object.entries(params)) {
		if (value === null)
			query.delete(name)
		else
			query.set(name, value)
	}
	const search = query.toString(),
		url    = search === '' ? location.pathname : `?${search}`
	if (push)
		history.pushState(null, '', url)
	else
		history.replaceState(null, '', url)
}

// The header

function bindSiteSelector() {
	on('#site-selector', 'change', (event, select) => {
		// Keep the period and grouping, but not the paths of the other site.
		const url = new URL(location.href)
		url.searchParams.set('site', select.value)
		url.searchParams.delete('filter')
		url.searchParams.delete('showrefs')
		location.href = url.toString()
	})
}

function bindTrackingCode() {
	const dropdown = $1('#tracking-code')
	if (!dropdown)
		return
	const snippet = $1('#tracking-snippet'),
		status  = $1('#copy-code-status')

	on(snippet, 'click', () => snippet.select())
	on('#copy-tracking-code', 'click', async () => {
		status.textContent = ''
		try {
			await navigator.clipboard.writeText(snippet.value)
			status.textContent = 'Copied!'
		} catch {
			// Clipboard access may be unavailable on a plain HTTP installation.
			snippet.focus()
			snippet.select()
			let copied = false
			try { copied = document.execCommand('copy') } catch { }
			status.textContent = copied ? 'Copied!' : 'Code selected. Press ⌘C or Ctrl+C to copy.'
		}
	})

	on(document, 'click', (event) => {
		if (!dropdown.contains(event.target))
			dropdown.open = false
	})
	on(document, 'keydown', (event) => {
		if (event.key === 'Escape' && dropdown.open) {
			dropdown.open = false
			$1('summary', dropdown).focus()
		}
	})
}

// The period form

function bindPeriodForm() {
	const form = $1('#dash-form')
	if (!form)
		return
	const start = $1('#period-start'),
		end   = $1('#period-end'),
		group = $1('#hl-group')

	// "Previous" and "Next" move the period by its own length.
	delegate(form, 'click', '#dash-move button', (event, button) => {
		event.preventDefault()
		const from = parseDay(start.value),
			to   = parseDay(end.value),
			days = daysInclusive(from, to)
		if (!Number.isFinite(days) || days < 1)
			return
		const move = button.value === 'prev' ? -days : days
		start.value = formatDay(addDays(from, move))
		end.value   = formatDay(addDays(to, move))
		form.requestSubmit()
	})

	on(form, 'submit', (event) => {
		// The server works out the dates of a "Last …" shortcut, in the
		// dashboard's timezone, and the period gets its default grouping
		// rather than keeping the current one.
		if (event.submitter?.name === 'period') {
			for (const input of [start, end, group])
				input.disabled = true
			return
		}
		if (parseDay(start.value) <= parseDay(end.value)) {
			// Send the clicked grouping button's value, not the current one.
			if (event.submitter?.name === 'group')
				group.disabled = true
			return
		}

		event.preventDefault()
		group.disabled = false
		if (!end.hasAttribute('aria-invalid')) {
			end.setAttribute('aria-invalid', 'true')
			end.classList.add('border-red-500')
			end.insertAdjacentHTML('afterend', ' <span class="text-xs text-red-600">end date is before start date</span>')
		}
	})

	// Submit on blur: date inputs emit change while the year is being typed.
	on('#period-start, #period-end', 'blur', (event, input) => {
		if (input.value && input.value !== input.defaultValue) {
			group.disabled = true
			form.requestSubmit()
		}
	})
}

// The path filter

// Reload the dashboard a moment after typing in the filter, so there's no
// need to press Enter.
function bindFilter() {
	const input = $1('#filter-paths')
	let timer

	on(input, 'keydown', (event) => {
		if (event.key === 'Enter')
			event.preventDefault()
	})
	on(input, 'input', () => {
		clearTimeout(timer)
		timer = setTimeout(async () => {
			setQuery({filter: input.value, showrefs: null}, {push: true})
			const loading = document.createElement('span')
			loading.className = 'absolute right-3 top-2 animate-pulse text-slate-400'
			loading.textContent = '…'
			input.after(loading)
			try {
				await reloadDashboard()
			} finally {
				loading.remove()
			}
		}, 300)
	})
}

// Mark what the filter matches in the paths of the pages list.
function highlightFilter() {
	const pattern = filterPattern($1('#filter-paths')?.value || '')
	if (!pattern)
		return

	for (const path of $$('.rows.pages .rlink .cutoff')) {
		if ($1('mark', path))  // Marked before more rows were loaded.
			continue
		const text  = path.textContent,
			parts = []
		let last = 0
		for (const match of text.matchAll(pattern)) {
			// The same yellow as the selected period.
			const mark = document.createElement('mark')
			mark.className = 'rounded-sm bg-yellow-200 font-semibold text-yellow-950 dark:bg-yellow-300/20 dark:text-yellow-200'
			mark.textContent = match[0]
			parts.push(text.slice(last, match.index), mark)
			last = match.index + match[0].length
		}
		if (parts.length > 0)
			path.replaceChildren(...parts, text.slice(last))
	}
}

// The widgets

// Set up the contents of the widgets; this runs again after a reload.
function initWidgets() {
	const query = new URLSearchParams(location.search)
	for (const totals of $$('.totals')) {
		const saved = $$('.metric[data-metric]', totals).find((m) => m.dataset.metric === query.get('metric'))
		if (saved)
			selectMetric(totals, saved)
	}
	for (const card of $$('[data-card-tabs]')) {
		const saved = $$('.card-tab[data-panel]', card).find((t) => t.dataset.panel === query.get(card.dataset.card))
		if (saved)
			selectCardTab(card, saved)
	}
	syncViewInputs()
	redrawMetricChart()
	highlightFilter()
}

// The selected metric and card tabs are in the query string, like the rest of
// the view. The first metric or tab is the default, and is left out.
function saveView(name, value, isDefault) {
	setQuery({[name]: isDefault ? null : value})
	syncViewInputs()
}

// Copy the selected metric and tabs to the period form, so that submitting it
// keeps them.
function syncViewInputs() {
	const form = $1('#dash-form')
	if (!form)
		return
	const query = new URLSearchParams(location.search),
		names = ['metric', ...$$('[data-card-tabs]').map((card) => card.dataset.card)]

	for (const input of $$('input[data-view]', form))
		input.remove()
	for (const name of names.filter((n) => query.has(n))) {
		const input = document.createElement('input')
		input.type = 'hidden'
		input.name = name
		input.value = query.get(name)
		input.dataset.view = ''
		form.append(input)
	}
}

function selectMetric(totals, button) {
	for (const metric of $$('.metric', totals))
		metric.setAttribute('aria-pressed', String(metric === button))
	const chart = $1('.chart[data-series]', totals)
	if (chart)
		chart.dataset.metric = button.dataset.metric
}

function selectCardTab(card, tab) {
	for (const t of $$('.card-tab[data-panel]', card))
		t.setAttribute('aria-selected', String(t === tab))
	for (const panel of $$('.card-panel[data-panel]', card))
		panel.hidden = panel.dataset.panel !== tab.dataset.panel
}

// The widgets are replaced on a reload, so their events are delegated from
// the document.
function bindWidgets() {
	delegate(document, 'click', '.totals .metric[data-metric]', (event, button) => {
		const totals = button.closest('.totals'),
			chart  = $1('.chart[data-series]', totals)
		if (!chart || chart.dataset.metric === button.dataset.metric)
			return
		selectMetric(totals, button)
		saveView('metric', button.dataset.metric, button === $1('.metric[data-metric]', totals))
		redrawMetricChart()
	})

	delegate(document, 'click', '[data-card-tabs] .card-tab[data-panel]', (event, tab) => {
		const card = tab.closest('[data-card-tabs]')
		selectCardTab(card, tab)
		saveView(card.dataset.card, tab.dataset.panel, tab === $1('.card-tab[data-panel]', card))
	})

	// "Show more" and "Show less" of a chart or the pages list. The element
	// around them has the widget name, and the key and total of a detail.
	const dataRows = (rows) => $$(':scope > .hchart-row', rows)
	const isDetail = (el) => Boolean(el?.classList.contains('detail'))

	delegate(document, 'click', '.load-btns .load-more', (event, more) => {
		event.preventDefault()
		const buttons = more.closest('.load-btns'),
			less    = $1('.load-less', buttons),
			chart   = buttons.parentElement,
			rows    = $1('.rows', chart)
		// "Show less" goes back to the rows there were at first.
		rows.dataset.pagesize ||= dataRows(rows).length

		whileBusy(more, async () => {
			const data = await load(WIDGET_URL, {
				widget: chart.dataset.widget,
				key:    chart.dataset.key || '',
				total:  chart.dataset.total || totalVisits(),
				offset: dataRows(rows).length,
			})
			if (!data)
				return
			rows.insertAdjacentHTML('beforeend', data.html)
			highlightFilter()
			more.classList.toggle('hidden', !data.more)
			less.classList.remove('hidden')
			// The line between the two links.
			less.classList.toggle('border-l', data.more)
			less.classList.toggle('pl-3', data.more)
		})
	})

	delegate(document, 'click', '.load-btns .load-less', (event, less) => {
		event.preventDefault()
		const buttons = less.closest('.load-btns'),
			rows    = $1('.rows', buttons.parentElement)
		for (const row of dataRows(rows).slice(Number(rows.dataset.pagesize))) {
			if (isDetail(row.nextElementSibling))
				row.nextElementSibling.remove()
			row.remove()
		}
		less.classList.add('hidden')
		$1('.load-more', buttons).classList.remove('hidden')
	})

	// Show the detail of a row below it, or hide it again. For a page these
	// are its referrers, which is in the query string as "showrefs".
	delegate(document, 'click', '.hchart .load-detail', (event, link) => {
		event.preventDefault()
		const row    = link.closest('.hchart-row'),
			chart  = row.closest('.hchart'),
			isPage = row.hasAttribute('data-id')

		if (isDetail(row.nextElementSibling)) {
			row.nextElementSibling.remove()
			row.classList.remove('target')
			if (isPage)
				setQuery({showrefs: null}, {push: true})
			return
		}
		if (isPage)
			setQuery({showrefs: row.dataset.key}, {push: true})

		whileBusy($1('.bar-c', link) || link, async () => {
			const data = await load(WIDGET_URL, {
				widget: chart.dataset.widget,
				key:    row.dataset.key,
				total:  row.dataset.detailTotal || totalVisits(),
			})
			if (!data)
				return
			// One detail at a time.
			for (const detail of $$('.detail', chart))
				detail.remove()
			for (const target of $$('.target', chart))
				target.classList.remove('target')
			row.insertAdjacentHTML('afterend', data.html)
			row.classList.add('target')
		})
	})
}
