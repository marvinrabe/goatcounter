// The path filter of the dashboard, parsed the same way as PathFilter on the
// server: keywords are whole words, and all other words are the text to find.

const KEYWORDS = new Set(['at:start', 'at:end', 'is:event', 'is:pageview', 'in:path', ':not'])

export function parseFilter(query) {
	const words = query.split(/\s+/).filter((w) => w !== '')
	return {
		text:     words.filter((w) => !KEYWORDS.has(w)).join(' '),
		keywords: new Set(words.filter((w) => KEYWORDS.has(w))),
	}
}

// Get a RegExp for the part of a path the filter matches on, or null if there
// is nothing to highlight: no text, or a filter for the paths without it.
export function filterPattern(query) {
	const {text, keywords} = parseFilter(query)
	if (text === '' || keywords.has(':not'))
		return null
	const literal = text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
	return new RegExp((keywords.has('at:start') ? '^' : '') + literal + (keywords.has('at:end') ? '$' : ''), 'gi')
}
