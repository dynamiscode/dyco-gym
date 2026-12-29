import { strict as assert } from 'node:assert'
import { test } from 'node:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import Markdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { rehypeNotesUnderline } from './notes-underline.ts'

const render = (notes) => renderToStaticMarkup(createElement(Markdown, {
  remarkPlugins: [remarkGfm], rehypePlugins: [rehypeNotesUnderline], children: notes,
}))

test('paired notes underline renders alongside Markdown formatting', () => {
  assert.equal(render('<u>one **two** <u>three</u></u> and ~~four~~'),
    '<p><u>one <strong>two</strong> <u>three</u></u> and <del>four</del></p>')
})

test('only paired, bare underline tokens become elements', () => {
  assert.equal(render('<u title="note">one</u> <strong>two</strong> `<u>three</u>` <u>four'),
    '<p>&lt;u title=&quot;note&quot;&gt;one&lt;/u&gt; &lt;strong&gt;two&lt;/strong&gt; <code>&lt;u&gt;three&lt;/u&gt;</code> &lt;u&gt;four</p>')
  assert.equal(render('&lt;u&gt;literal&lt;/u&gt;'), '<p>&lt;u&gt;literal&lt;/u&gt;</p>')
})
