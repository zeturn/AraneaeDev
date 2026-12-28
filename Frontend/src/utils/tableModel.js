// Search, filters and pages of a list that is already loaded. The same file is
// used by every console of the pipeline, so change it in all of them.
export const PAGE_SIZES = [10, 25, 50, 100]

const plain = (value) => (value == null || typeof value === 'object' ? '' : String(value))
export const rowText = (row) => (row && typeof row === 'object' ? Object.values(row).map(plain).join(' ') : plain(row))

// filters: [{ name, label, get?, options?, all? }]. Without `options` the
// choices are the values that the rows have.
export function filterChoices(rows, filter) {
  if (filter.options) return filter.options.map((o) => ({ ...o, value: String(o.value) }))
  const get = filter.get || ((row) => row[filter.name])
  const values = [...new Set(rows.map((row) => plain(get(row))).filter(Boolean))].sort((a, b) => a.localeCompare(b, 'zh-CN'))
  return values.map((value) => ({ value, label: filter.format ? filter.format(value) : value }))
}

export function filterRows(rows, { values, filters = [], text = rowText }) {
  const words = plain(values.q).trim().toLowerCase().split(/\s+/).filter(Boolean)
  const set = filters.filter((f) => plain(values[f.name]) !== '')
  if (!words.length && !set.length) return rows
  return rows.filter((row) => {
    for (const f of set) {
      const get = f.get || ((r) => r[f.name])
      if (f.match ? !f.match(row, values[f.name]) : plain(get(row)) !== plain(values[f.name])) return false
    }
    if (!words.length) return true
    const all = plain(text(row)).toLowerCase()
    return words.every((word) => all.includes(word))
  })
}

export function pageOf(rows, page, size) {
  const pages = Math.max(1, Math.ceil(rows.length / size))
  const current = Math.min(Math.max(1, page), pages)
  const start = (current - 1) * size
  return { page: current, pages, total: rows.length, from: rows.length ? start + 1 : 0, to: Math.min(rows.length, start + size), rows: rows.slice(start, start + size) }
}
