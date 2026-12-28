import { computed, reactive, ref, unref } from 'vue'
import { filterChoices, filterRows, pageOf } from '@/utils/tableModel.js'

let nextId = 0

// Shared search, filter and pagination state for an already-loaded list.
// Refreshing rows preserves the current page and keeps the filter bar open;
// changing a filter, search query, or page size resets back to page 1.
export function useTable(rowsRefOrGetter, { filters = [], text, pageSize = 10 } = {}) {
  const id = `table-filter-${++nextId}`
  const open = ref(false)
  const values = ref({ q: '' })
  const page = ref(1)
  const size = ref(pageSize)

  const all = computed(() => {
    const raw = typeof rowsRefOrGetter === 'function' ? rowsRefOrGetter() : unref(rowsRefOrGetter)
    return Array.isArray(raw) ? raw : []
  })

  const filterList = computed(() => {
    const raw = typeof filters === 'function' ? filters() : unref(filters)
    return Array.isArray(raw) ? raw : []
  })

  const found = computed(() =>
    filterRows(all.value, {
      values: values.value,
      filters: filterList.value,
      ...(text ? { text } : {}),
    })
  )

  const view = computed(() => pageOf(found.value, page.value, size.value))

  const set = computed(() => {
    const names = ['q', ...filterList.value.map((f) => f.name)]
    return names.filter((name) => String(values.value[name] ?? '').trim() !== '')
  })

  const choices = computed(() =>
    open.value ? filterList.value.map((f) => filterChoices(all.value, f)) : []
  )

  const rows = computed(() => view.value.rows)
  const total = computed(() => view.value.total)
  const from = computed(() => view.value.from)
  const to = computed(() => view.value.to)
  const currentPage = computed(() => view.value.page)
  const pages = computed(() => view.value.pages)

  function change(next) {
    values.value = { ...values.value, ...next }
    page.value = 1
  }

  function clear() {
    values.value = { q: '' }
    page.value = 1
  }

  function setPage(next) {
    const n = Number(next)
    page.value = Number.isFinite(n) && n >= 1 ? Math.floor(n) : 1
  }

  function setSize(next) {
    const n = Number(next)
    if (Number.isFinite(n) && n > 0) {
      size.value = n
      page.value = 1
    }
  }

  function toggle() {
    open.value = !open.value
  }

  return reactive({
    id,
    all,
    found,
    rows,
    total,
    from,
    to,
    page: currentPage,
    pages,
    size,
    open,
    values,
    set,
    filters: filterList,
    choices,
    change,
    clear,
    setPage,
    setSize,
    toggle,
  })
}
