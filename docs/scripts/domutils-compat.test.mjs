import assert from 'node:assert/strict'
import test from 'node:test'
import * as dom from '../compat/domutils/index.js'

// Cheerio and css-select 5 use the legacy domutils type-guard exports.
test('legacy adapters can inspect nodes from domhandler', () => {
    const text = new dom.Text('Hello')
    const paragraph = new dom.Element('p', {}, [text])
    assert.equal(dom.isTag(paragraph), true)
    assert.equal(dom.isTag(text), false)
    assert.equal(dom.isText(text), true)
    assert.equal(dom.hasChildren(paragraph), true)
    assert.equal(dom.textContent(paragraph), 'Hello')
})

test('patched DOM operations preserve parent and sibling relationships', () => {
    const document = new dom.Document([])
    const first = new dom.Element('p', {}, [new dom.Text('First')])
    const second = new dom.Element('p', {}, [new dom.Text('Second')])
    dom.appendChild(document, first)
    dom.appendChild(document, second)
    assert.equal(dom.getParent(first), document)
    assert.equal(dom.nextElementSibling(first), second)
    assert.deepEqual(dom.getElementsByTagName('p', document), [first, second])
    dom.removeElement(first)
    assert.deepEqual(dom.getChildren(document), [second])
    assert.equal(dom.textContent(document), 'Second')
})
