<template>
  <div
    v-if="list.open"
    :id="list.id"
    role="search"
    :aria-label="$t('搜索和筛选')"
    class="mb-4 flex flex-wrap items-end gap-3"
  >
    <div class="min-w-0 max-w-lg flex-[2_1_14rem]">
      <label class="mb-1 block text-xs font-medium text-slate-600" :for="`${list.id}-q`">{{ $t('搜索') }}</label>
      <input
        :id="`${list.id}-q`"
        ref="searchInput"
        type="search"
        class="field-input !py-2"
        :placeholder="$t('列表里的任意文字')"
        :value="list.values.q"
        @input="list.change({ q: $event.target.value })"
        @keydown.enter.prevent
      />
    </div>
    <div v-for="(f, i) in list.filters" :key="f.name" class="min-w-0 max-w-64 flex-[1_1_10rem]">
      <label class="mb-1 block text-xs font-medium text-slate-600" :for="`${list.id}-${f.name}`">{{ f.label }}</label>
      <select
        :id="`${list.id}-${f.name}`"
        class="field-input !py-2 !pr-9"
        :value="String(list.values[f.name] ?? '')"
        @change="list.change({ [f.name]: $event.target.value })"
      >
        <option value="">{{ f.all || $t('全部') }}</option>
        <option v-for="o in optionsFor(f, i)" :key="o.value" :value="o.value">{{ o.label }}</option>
      </select>
    </div>
    <div v-if="list.set.length > 0" class="flex items-end">
      <button type="button" class="btn-muted !py-2" @click="list.clear()">{{ $t('清除') }}</button>
    </div>
  </div>
</template>

<script>
export default {
  name: 'TableFilter',
  props: {
    list: {
      type: Object,
      required: true,
    },
  },
  watch: {
    'list.open'(isOpen) {
      if (isOpen) {
        this.$nextTick(() => {
          this.$refs.searchInput?.focus()
        })
      }
    },
  },
  mounted() {
    if (this.list.open) {
      this.$nextTick(() => {
        this.$refs.searchInput?.focus()
      })
    }
  },
  methods: {
    optionsFor(filter, index) {
      const choices = (this.list.choices && this.list.choices[index]) || []
      const value = String(this.list.values[filter.name] ?? '')
      if (value && !choices.some((o) => o.value === value)) {
        return [...choices, { value, label: value }]
      }
      return choices
    },
  },
}
</script>
