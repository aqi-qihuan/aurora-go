// 卡片摘要清洗：后端卡片接口已返回纯文本摘要，这里仅做 HTML 残留与常见实体的兜底清理
export function cleanExcerpt(text: any): string {
  if (typeof text !== 'string' || text === '') return ''
  return text
    .replace(/<[^>]*>/g, '')
    .replace(/&nbsp;/gi, ' ')
    .replace(/&npsp;/gi, '')
    .replace(/&gt;/g, '>')
    .replace(/&lt;/g, '<')
    .replace(/&amp;/g, '&')
    .trim()
}
