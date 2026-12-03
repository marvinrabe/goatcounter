import assert from 'node:assert/strict'
import {test} from 'node:test'

import {filterPattern, parseFilter} from './filter.js'

test('parseFilter takes keywords as whole words', () => {
	const {text, keywords} = parseFilter('  /blog at:start  my post :not ')
	assert.equal(text, '/blog my post')
	assert.deepEqual([...keywords].sort(), [':not', 'at:start'])
	assert.equal(parseFilter('notable:not').text, 'notable:not')
	assert.equal(parseFilter('').text, '')
})

test('filterPattern', () => {
	const found = (query, path) => [...path.matchAll(filterPattern(query))].map((m) => m[0])
	assert.deepEqual(found('blog', '/Blog/blog'), ['Blog', 'blog'])
	assert.deepEqual(found('/blog at:start', '/blog/blog'), ['/blog'])
	assert.deepEqual(found('one at:end', '/one/one'), ['one'])
	assert.deepEqual(found('a.b (c)', '/a.b (c) axb (c)'), ['a.b (c)'])
	assert.equal(filterPattern('is:event'), null)
	assert.equal(filterPattern('blog :not'), null)
})
