// The few DOM helpers the dashboard needs.

// $1 gets the first element matching a selector within root, or null; $$
// gets all of them as an array.
export const $1 = (selector, root = document) => root.querySelector(selector)
export const $$ = (selector, root = document) => [...root.querySelectorAll(selector)]

// Listen for an event on an element, or on every element matching a selector.
// The handler gets the event and the element. A missing element is skipped.
export function on(target, type, handler) {
	const elements = typeof target === 'string' ? $$(target) : [target]
	for (const el of elements)
		el?.addEventListener(type, (event) => handler(event, el))
}

// Listen on root for an event from any descendant matching the selector, also
// descendants added later. The handler gets the event and that descendant.
export function delegate(root, type, selector, handler) {
	root.addEventListener(type, (event) => {
		const el = event.target.closest?.(selector)
		if (el && root.contains(el))
			handler(event, el)
	})
}

// Parse HTML to a document fragment. A <template> takes any element as its
// child, also a lone table row.
export function parseHTML(html) {
	const template = document.createElement('template')
	template.innerHTML = html
	return template.content
}
