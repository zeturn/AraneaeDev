<!-- 与 HashSlip 的“#”同一套方块图标；public/favicon.svg 是同一个图形。 -->
<template>
  <svg viewBox="0 0 32 32" :width="size" :height="size" class="shrink-0 text-blue-600" aria-hidden="true">
    <rect width="32" height="32" rx="8" fill="currentColor" />
    <path
      transform="translate(16 16) scale(.88) translate(-16 -16)"
      fill="none"
      stroke="#fff"
      stroke-width="2.7"
      stroke-linecap="round"
      d="M16 7.5V24.5M8.6 11.75 23.4 20.25M8.6 20.25 23.4 11.75"
    />
  </svg>
</template>

<script lang="ts" setup>
withDefaults(defineProps<{ size?: number }>(), { size: 24 })
</script>
