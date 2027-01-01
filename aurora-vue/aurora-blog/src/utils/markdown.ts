import MarkdownIt from 'markdown-it'
import markdownItKatexExternal from 'markdown-it-katex-external'
import { full as markdownItEmoji } from 'markdown-it-emoji'
import markdownItContainer from 'markdown-it-container'
import markdownItSup from 'markdown-it-sup'
import markdownItSub from 'markdown-it-sub'
import markdownItFootnote from 'markdown-it-footnote'
import markdownItAbbr from 'markdown-it-abbr'
import markdownItIns from 'markdown-it-ins'
import markdownItMark from 'markdown-it-mark'
import markdownItKatex from '@iktakahiro/markdown-it-katex'

const MERMAID_BLOCK_RE = /(^|\n)\s*```\s*mermaid\b/i

function createMarkdown() {
  return new MarkdownIt({
    html: true
  })
    .use(markdownItKatexExternal)
    .use(markdownItEmoji)
    .use(markdownItContainer, 'hljs-center')
    .use(markdownItContainer, 'hljs-left')
    .use(markdownItContainer, 'hljs-right')
    .use(markdownItSup)
    .use(markdownItSub)
    .use(markdownItFootnote)
    .use(markdownItAbbr)
    .use(markdownItIns)
    .use(markdownItMark)
    .use(markdownItKatex)
}

export default function markdownToHtml(content: any) {
  if (typeof content !== 'string' || content === '') return ''
  return createMarkdown().render(content)
}

// 仅在正文包含 ```mermaid 代码块时才动态加载 Mermaid 插件（避免首屏加载 elkjs/cytoscape 等大依赖）
export async function markdownToHtmlWithMermaid(content: any): Promise<string> {
  if (typeof content !== 'string' || content === '') return ''
  if (!MERMAID_BLOCK_RE.test(content)) {
    return createMarkdown().render(content)
  }
  const mermaidPlugin = (await import('@agoose77/markdown-it-mermaid')).default
  const md = createMarkdown().use(mermaidPlugin)
  return md.render(content)
}
