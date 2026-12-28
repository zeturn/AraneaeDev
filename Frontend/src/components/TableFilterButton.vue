<template>
  <span class="relative inline-flex shrink-0">
    <button
      type="button"
      class="inline-flex h-8 w-8 items-center justify-center rounded-xl transition focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-[var(--focus)]"
      :class="active ? 'bg-raised text-[var(--accent)]' : 'btn-muted !h-8 !w-8 !p-0 text-slate-500 hover:bg-raised hover:text-slate-800'"
      :title="$t('搜索和筛选')"
      :aria-label="title ? $t('搜索和筛选：{title}', { title }) : $t('搜索和筛选')"
      :aria-expanded="list.open"
      :aria-controls="list.open ? list.id : undefined"
      @click="list.toggle()"
    >
      <svg
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <circle cx="10.5" cy="10.5" r="8.5" />
        <path d="m21.5 21.5-5-5" />
        <path d="M6.6 7.4h7.8l-2.9 3.7v3.1l-2 1v-4.1z" fill="currentColor" stroke-width="1.2" />
      </svg>
    </button>
    <span
      v-if="list.set.length > 0"
      class="pointer-events-none absolute -right-1 -top-1 min-w-4 rounded-full bg-green-700 px-1 text-center text-[10px] font-bold leading-4 text-white"
      :aria-label="$t('已设 {n} 个条件', { n: list.set.length })"
    >
      {{ list.set.length }}
    </span>
  </span>
</template>

<script>
export default {
  name: 'TableFilterButton',
  props: {
    list: {
      type: Object,
      required: true,
    },
    title: {
      type: String,
      default: '',
    },
  },
  computed: {
    active() {
      return Boolean(this.list && (this.list.open || (this.list.set && this.list.set.length > 0)))
    },
  },
}
</script>
