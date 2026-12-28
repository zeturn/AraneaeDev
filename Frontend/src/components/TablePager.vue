<template>
  <div
    v-if="list.total > pageSizes[0]"
    class="mt-3 flex flex-wrap items-center justify-end gap-x-4 gap-y-2 text-xs text-slate-500"
    role="navigation"
    :aria-label="$t('分页')"
  >
    <span class="mr-auto tabular-nums">
      {{ $t('{from}–{to}，共 {n} 条', { from: list.from, to: list.to, n: formatNumber(list.total) }) }}
    </span>
    <div class="flex items-center gap-2">
      <span aria-hidden="true">{{ $t('每页') }}</span>
      <select
        class="w-20 !py-1.5 !pl-3 !pr-8 text-xs"
        :aria-label="$t('每页行数')"
        :value="String(list.size)"
        @change="list.setSize($event.target.value)"
      >
        <option v-for="n in pageSizes" :key="n" :value="String(n)">{{ n }}</option>
      </select>
    </div>
    <div class="flex items-center gap-1">
      <button
        type="button"
        class="btn-muted !h-7 !w-7 !p-0 text-slate-600 hover:bg-raised disabled:cursor-not-allowed disabled:opacity-40"
        :aria-label="$t('上一页')"
        :title="$t('上一页')"
        :disabled="list.page <= 1"
        @click="list.setPage(list.page - 1)"
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="m15 18-6-6 6-6" />
        </svg>
      </button>
      <span class="min-w-[3.25rem] text-center tabular-nums">{{ list.page }} / {{ list.pages }}</span>
      <button
        type="button"
        class="btn-muted !h-7 !w-7 !p-0 text-slate-600 hover:bg-raised disabled:cursor-not-allowed disabled:opacity-40"
        :aria-label="$t('下一页')"
        :title="$t('下一页')"
        :disabled="list.page >= list.pages"
        @click="list.setPage(list.page + 1)"
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="m9 18 6-6-6-6" />
        </svg>
      </button>
    </div>
  </div>
</template>

<script>
import { PAGE_SIZES } from '@/utils/tableModel.js'

export default {
  name: 'TablePager',
  props: {
    list: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      pageSizes: PAGE_SIZES,
    }
  },
  methods: {
    formatNumber(n) {
      const locale = this.$i18n?.locale || 'zh-CN'
      return Number(n || 0).toLocaleString(locale)
    },
  },
}
</script>
