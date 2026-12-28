export interface TableFilterOption { value: string; label: string }
export interface TableFilterField<T = any> {
  name: string
  label: string
  all?: string
  options?: { value: string | number; label: string }[]
  get?: (row: T) => unknown
  format?: (value: string) => string
  match?: (row: T, value: string) => boolean
}
export interface TableList<T = any> {
  id: string
  all: T[]
  found: T[]
  rows: T[]
  total: number
  from: number
  to: number
  page: number
  pages: number
  size: number
  open: boolean
  values: Record<string, string>
  set: string[]
  filters: TableFilterField<T>[]
  choices: TableFilterOption[][]
  change(next: Record<string, string>): void
  clear(): void
  setPage(page: number): void
  setSize(size: number | string): void
  toggle(): void
}
export function useTable<T = any>(
  rows: unknown,
  options?: { filters?: TableFilterField<T>[] | (() => TableFilterField<T>[]) | { value: TableFilterField<T>[] }; text?: (row: T) => string; pageSize?: number },
): TableList<T>
