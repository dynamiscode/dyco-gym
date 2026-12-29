import type { Element, ElementContent, Root } from 'hast'

// Convert only paired, bare underline tags. Leave all other raw HTML to
// react-markdown's normal text-only handling.
export function rehypeNotesUnderline() {
  return function transform(root: Root) {
    function visit(parent: Root | Element) {
      for (const child of parent.children) {
        if (child.type !== 'element') continue
        visit(child)

        const openings: number[] = []
        const pairs = new Set<number>()
        child.children.forEach((node, index) => {
          if (node.type !== 'raw') return
          if (/^<u\s*>$/i.test(node.value)) openings.push(index)
          else if (/^<\/u\s*>$/i.test(node.value)) {
            const opening = openings.pop()
            if (opening !== undefined) {
              pairs.add(opening)
              pairs.add(index)
            }
          }
        })
        if (!pairs.size) continue

        const content: ElementContent[] = []
        const stack = [content]
        child.children.forEach((node, index) => {
          const current = stack[stack.length - 1]
          if (!pairs.has(index) || node.type !== 'raw') current.push(node)
          else if (node.value.startsWith('</')) stack.pop()
          else {
            const underline: Element = { type: 'element', tagName: 'u', properties: {}, children: [] }
            current.push(underline)
            stack.push(underline.children)
          }
        })
        child.children = content
      }
    }
    visit(root)
  }
}
