<!-- Live view of the crawlers: what is being fetched now, and what each source last returned. -->
<script lang="ts" setup>
import {useRoute} from 'vue-router';
import {computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch} from 'vue';
import {resolvedTheme} from '@/utils/theme.js';
import ApiService from '@/services/ApiService.js';
import Aprons from '@/views/Aprons/Aprons.vue';
import {useI18n} from '@/i18n';
import {createLanes, nextCron, outcome} from '@/utils/crawl.js';
import {useTable} from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

const {t, locale} = useI18n();
const POLL_MS = 3000;
const SPAN_MS = 10 * 60 * 1000;
const KEEP_MS = 40 * 60 * 1000;
const COLORS: Record<string, string> = {
  active: '--status-active', items: '--status-active', done: '--status-active', same: '--overview-same', hold: '--overview-hold', failed: '--status-danger', lost: '--overview-same',
};

const runs = reactive(new Map<string, any>());
const tasks = ref<any[]>([]);
const schedules = ref<any[]>([]);
const latest = ref<Record<string, any>>({});
const now = ref(Date.now());
const error = ref('');
const loaded = ref(false);
const problemsOnly = ref(false);
const lanes = createLanes();
// The server's clock decides, so a wrong clock on this computer moves nothing.
let clockOffset = 0;
const serverNow = () => Date.now() + clockOffset;

const list = (response: any, key?: string) => {
  const data = response?.data;
  if (Array.isArray(data)) return data;
  return (key && Array.isArray(data?.[key]) ? data[key] : data?.results) || [];
};

async function loadRuns() {
  const response = await ApiService.getRuns();
  const date = Date.parse(response?.headers?.date || '');
  if (date && Math.abs(date - serverNow()) > 2000) clockOffset = date - Date.now();
  const at = serverNow();
  for (const run of list(response, 'records')) runs.set(run.id, run);
  for (const [id, run] of runs) if (at - Date.parse(run.created_at) > KEEP_MS) runs.delete(id);
  lanes.place([...runs.values()], at);

  const seen: Record<string, any> = {...latest.value};
  for (const run of runs.values()) {
    const kind = outcome(run, at).kind;
    if (kind === 'active' || kind === 'lost') continue;
    if (!seen[run.task_id] || Date.parse(run.created_at) >= Date.parse(seen[run.task_id].created_at)) seen[run.task_id] = run;
  }
  latest.value = seen;
}

async function loadSources() {
  const [taskList, scheduleList] = await Promise.all([ApiService.getTasks(), ApiService.getSchedules()]);
  tasks.value = list(taskList);
  schedules.value = list(scheduleList);
}

let stopped = false;
let timer = 0;
let sourcesAt = 0;
// Orion links to one source with ?task=<id>.
const route = useRoute();
let asked = typeof route.query.task === 'string' ? route.query.task : '';
async function poll() {
  if (!document.hidden) {
    try {
      if (Date.now() - sourcesAt > 60000) {
        await loadSources();
        sourcesAt = Date.now();
      }
      await loadRuns();
      error.value = '';
      loaded.value = true;
      if (asked) {
        open(asked);
        asked = '';
      }
    } catch (e: any) {
      error.value = e?.response?.status ? `HTTP ${e.response.status}` : (e?.message || String(e));
    }
  }
  if (!stopped) timer = window.setTimeout(poll, POLL_MS);
}

const nameOf = computed(() => new Map(tasks.value.map(task => [task.id, task.name])));
const recent = computed(() => [...runs.values()].filter(run => now.value - Date.parse(run.created_at) < SPAN_MS));
const active = computed(() => [...runs.values()]
  .filter(run => outcome(run, now.value).kind === 'active')
  .sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at)));
const activeTasks = computed(() => new Set(active.value.map(run => run.task_id)));

const sources = computed(() => tasks.value.filter(task => task.enabled !== false).map(task => {
  const run = latest.value[task.id];
  return {id: task.id, name: task.name, task, run, result: run ? outcome(run, now.value) : {kind: 'none'} as any};
}).sort((a, b) => a.name.localeCompare(b.name)));
const problems = computed(() => sources.value
  .filter(source => source.result.kind === 'failed' || source.result.kind === 'hold')
  .sort((a, b) => (b.result.failures || 0) - (a.result.failures || 0)));
const shown = computed(() => (problemsOnly.value ? problems.value : sources.value));

const outcomeLabel = (kind: string) => ({
  active: t('进行中'),
  items: t('抓到内容'),
  same: t('没有变化'),
  hold: t('连续失败，暂缓'),
  failed: t('失败'),
  done: t('已完成'),
  lost: t('没有回报结果'),
  none: t('最近没有运行'),
} as Record<string, string>)[kind] || kind;

const upcoming = computed(() => {
  const minute = Math.floor(now.value / 60000) * 60000;
  return schedules.value
    .filter(item => item.enabled !== false && item.cron_expr)
    .map(item => ({id: item.id, name: nameOf.value.get(item.task_id) || item.name, at: nextCron(item.cron_expr, minute)}))
    .filter(item => item.at)
    .sort((a: any, b: any) => a.at - b.at);
});

const sourcesTable = useTable(shown, {
  pageSize: 25,
  filters: () => [
    {
      name: 'status',
      label: t('状态'),
      get: (source: any) => (activeTasks.value.has(source.id) ? 'active' : source.result.kind),
      format: (value: string) => outcomeLabel(value),
    },
  ],
  text: (source: any) => [
    source.name,
    source.id,
    activeTasks.value.has(source.id) ? t('进行中') : describe(source.result),
  ].filter(Boolean).join(' '),
});

const upcomingTable = useTable(upcoming, {
  text: (item: any) => [item.name, item.id].filter(Boolean).join(' '),
});

const tiles = computed<Array<{label: string; value: string | number; hint?: string; tip?: string; bad?: boolean}>>(() => {
  const done = recent.value.filter(run => run.finished_at);
  const results = done.map(run => outcome(run, now.value));
  return [
    {label: t('进行中'), value: active.value.length, hint: active.value[0] ? nameOf.value.get(active.value[0].task_id) || '' : t('当前空闲')},
    {label: t('10 分钟内完成'), value: done.length, hint: t('其中 {n} 次内容没有变化', {n: results.filter(r => r.kind === 'same').length})},
    {label: t('10 分钟内抓到条目'), value: results.reduce((sum, r) => sum + (r.items || 0), 0).toLocaleString(), tip: t('含之前抓过的')},
    {label: t('抓不到的来源'), value: problems.value.length, hint: t('共 {n} 个来源', {n: sources.value.length}), bad: problems.value.length > 0},
  ];
});

const clock = (value: any) => (value ? new Date(value).toLocaleTimeString(locale.value, {hour12: false}) : '—');
const seconds = (ms: number) => {
  const s = Math.max(0, Math.round(ms / 1000));
  return s < 60 ? t('{n} 秒', {n: s}) : t('{m} 分 {s} 秒', {m: Math.floor(s / 60), s: s % 60});
};
const describe = (result: any) => ({
  items: () => t('抓到 {n} 条', {n: result.items}),
  same: () => t('没有变化'),
  hold: () => t('连续失败 {n} 次，{at} 再试', {n: result.failures, at: clock(result.until)}),
  failed: () => result.error || t('失败'),
  done: () => t('已完成'),
  active: () => t('进行中'),
  lost: () => t('没有回报结果'),
  none: () => t('最近没有运行'),
} as Record<string, () => string>)[result.kind]();
let chartColors: Record<string, string> = {};
const refreshChartColors = () => {
  const styles = getComputedStyle(document.documentElement);
  chartColors = Object.fromEntries(Object.entries(COLORS).map(([kind, token]) => [kind, styles.getPropertyValue(token).trim()]));
};
watch(resolvedTheme, refreshChartColors);
const color = (kind: string) => chartColors[kind] || getComputedStyle(document.documentElement).getPropertyValue('--overview-fallback').trim();

// ---- timeline -------------------------------------------------------------
const canvas = ref<HTMLCanvasElement | null>(null);
const tip = ref<any>(null);
let bars: any[] = [];
let frame = 0;
let lastDraw = 0;
const still = window.matchMedia('(prefers-reduced-motion: reduce)');

function draw(stamp: number) {
  frame = requestAnimationFrame(draw);
  if (stamp - lastDraw < (still.matches ? 1000 : 50)) return;
  lastDraw = stamp;
  const element = canvas.value;
  if (!element) return;
  const width = element.clientWidth, height = element.clientHeight, ratio = window.devicePixelRatio || 1;
  if (element.width !== Math.round(width * ratio) || element.height !== Math.round(height * ratio)) {
    element.width = Math.round(width * ratio);
    element.height = Math.round(height * ratio);
  }
  const g = element.getContext('2d')!;
  g.setTransform(ratio, 0, 0, ratio, 0, 0);
  g.clearRect(0, 0, width, height);
  const styles = getComputedStyle(document.documentElement);
  chartColors = Object.fromEntries(Object.entries(COLORS).map(([kind, token]) => [kind, styles.getPropertyValue(token).trim()]));
  const gridColor = styles.getPropertyValue('--chart-grid').trim();
  const labelColor = styles.getPropertyValue('--chart-label').trim();
  const lineColor = styles.getPropertyValue('--chart-line').trim();
  const at = serverNow(), right = width - 14, bottom = height - 22;
  const x = (time: number) => right - ((at - time) / SPAN_MS) * right;

  g.font = '11px system-ui, sans-serif';
  g.textAlign = 'center';
  for (let time = Math.floor(at / 120000) * 120000; x(time) > 20; time -= 120000) {
    g.fillStyle = gridColor;
    g.fillRect(Math.round(x(time)), 0, 1, bottom);
    g.fillStyle = labelColor;
    if (x(time) < right - 20) g.fillText(new Date(time).toLocaleTimeString(locale.value, {hour12: false, hour: '2-digit', minute: '2-digit'}), x(time), height - 6);
  }
  const visible = [...runs.values()].filter(run => lanes.get(run.id) !== undefined
    && at - Date.parse(run.finished_at || new Date(at).toISOString()) < SPAN_MS);
  const rows = Math.max(12, ...visible.map(run => lanes.get(run.id)! + 1));
  const step = bottom / rows, thick = Math.max(2, Math.min(12, step - 2));
  bars = [];
  for (const run of visible) {
    const result = outcome(run, at);
    if (result.kind === 'lost') continue;
    const y = lanes.get(run.id)! * step + (step - thick) / 2;
    const from = x(Date.parse(run.created_at));
    const start = run.started_at ? x(Date.parse(run.started_at)) : from;
    const end = Math.max(start + 3, run.finished_at ? x(Date.parse(run.finished_at)) : right);
    g.fillStyle = color(result.kind);
    if (result.kind === 'active') {
      g.globalAlpha = still.matches ? 0.35 : 0.3 + 0.15 * Math.sin(stamp / 300);
      g.fillRect(from, y, end - from, thick);
      g.globalAlpha = 1;
      g.fillRect(right - 2, y, 3, thick);
    } else {
      g.globalAlpha = 0.18;
      g.fillRect(from, y, start - from, thick);
      g.globalAlpha = 1;
      g.beginPath();
      g.roundRect(start, y, end - start, thick, Math.min(3, thick / 2));
      g.fill();
    }
    bars.push({run, x0: from, x1: end, y0: y - 1, y1: y + thick + 1});
  }
  g.fillStyle = lineColor;
  g.fillRect(right + 1, 0, 1, bottom);
}

const barAt = (event: MouseEvent) => {
  const box = canvas.value!.getBoundingClientRect();
  const px = event.clientX - box.left, py = event.clientY - box.top;
  const hits = bars.filter(b => px >= b.x0 - 3 && px <= b.x1 + 3 && py >= b.y0 && py <= b.y1);
  return {bar: hits[hits.length - 1], px, py, width: box.width};
};
const hover = (event: MouseEvent) => {
  const {bar, px, py, width} = barAt(event);
  tip.value = bar ? {run: bar.run, left: Math.min(px + 12, width - 250), top: py + 14} : null;
};
const pick = (event: MouseEvent) => {
  const {bar} = barAt(event);
  if (bar) open(bar.run.task_id);
};
const tookOf = (run: any) => (run.finished_at && run.started_at
  ? t('用时 {n}', {n: seconds(Date.parse(run.finished_at) - Date.parse(run.started_at))})
  : t('已 {n}', {n: seconds(now.value - Date.parse(run.created_at))}));

// ---- one source -----------------------------------------------------------
const dialog = ref<HTMLDialogElement | null>(null);
const chosen = ref<any>(null);
const history = ref<any[] | null>(null);
const historyError = ref('');
const historyTable = useTable(() => history.value || [], {
  filters: () => [
    {
      name: 'kind',
      label: t('结果'),
      get: (run: any) => outcome(run, now.value).kind,
      format: (value: string) => outcomeLabel(value),
    },
  ],
  text: (run: any) => [
    run.id,
    clock(run.created_at),
    describe(outcome(run, now.value)),
    tookOf(run),
  ].filter(Boolean).join(' '),
});
async function open(taskId: string) {
  historyTable.clear();
  const task = tasks.value.find(item => item.id === taskId);
  if (!task) return;
  chosen.value = task;
  history.value = null;
  historyError.value = '';
  await nextTick();
  dialog.value?.showModal();
  try {
    const found = list(await ApiService.getTaskRuns(taskId), 'records');
    if (chosen.value?.id === taskId) history.value = found;
  } catch (e: any) {
    historyError.value = e?.message || String(e);
  }
}

let ticker = 0;
onMounted(() => {
  poll();
  ticker = window.setInterval(() => { now.value = serverNow(); }, 1000);
  frame = requestAnimationFrame(draw);
});
onBeforeUnmount(() => {
  stopped = true;
  clearTimeout(timer);
  clearInterval(ticker);
  cancelAnimationFrame(frame);
});

const legend = computed(() => [
  {kind: 'active', label: t('进行中')}, {kind: 'items', label: t('抓到内容')}, {kind: 'same', label: t('没有变化')},
  {kind: 'hold', label: t('连续失败，暂缓')}, {kind: 'failed', label: t('失败')},
]);
</script>

<template>
  <Aprons>
    <div class="mb-4 flex flex-wrap items-center gap-3">
      <h1 class="m-2 text-3xl text-gray-500">{{ $t('总览') }}</h1>
      <span class="ml-auto inline-flex items-center gap-2 text-xs text-slate-600" role="status">
        <span class="h-2.5 w-2.5 rounded-full" :style="{background: error ? 'var(--status-danger)' : loaded ? 'var(--overview-success)' : 'var(--overview-fallback)'}"></span>
        {{ error ? $t('刷新失败：{e}', {e: error}) : loaded ? $t('实时，每 3 秒刷新') : $t('连接中') }}
      </span>
    </div>

    <div class="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
      <div v-for="tile in tiles" :key="tile.label" class="min-w-0 rounded-lg bg-raised p-4">
        <div class="text-xs text-slate-600" :title="tile.tip || undefined">{{ tile.label }}</div>
        <div class="mt-1 text-2xl font-semibold tabular-nums" :class="tile.bad ? 'text-red-700' : 'text-slate-900'">{{ loaded ? tile.value : '—' }}</div>
        <div v-if="tile.hint" class="mt-1 truncate text-xs text-slate-500" :title="tile.hint">{{ tile.hint }}</div>
      </div>
    </div>

    <section class="mb-4 rounded-lg border border-slate-200 p-4">
      <div class="mb-2 flex flex-wrap items-center gap-x-4 gap-y-1">
        <h2
          class="mr-auto cursor-help text-sm font-semibold text-slate-900 underline decoration-dotted decoration-slate-300 underline-offset-4"
          tabindex="0"
          :title="$t('这里画的是最近 10 分钟的全部抓取，大多已经抓完；只有右端碰到竖线、正在闪动的才是进行中。浅色部分是排队时间。点一条看这个来源的历史。')"
        >{{ $t('最近 10 分钟的抓取') }}</h2>
        <span v-for="item in legend" :key="item.kind" class="inline-flex items-center gap-1.5 text-xs text-slate-600">
          <span class="h-2.5 w-4 rounded-sm" :style="{background: color(item.kind), opacity: item.kind === 'active' ? 0.4 : 1}"></span>{{ item.label }}
        </span>
      </div>
      <div class="relative">
        <canvas ref="canvas" class="block h-64 w-full cursor-pointer" role="img"
                :aria-label="$t('最近 10 分钟的抓取')" @mousemove="hover" @mouseleave="tip = null" @click="pick"></canvas>
        <div v-if="tip" class="pointer-events-none absolute z-10 w-60 rounded-md border border-slate-200 bg-white p-2 text-xs"
             :style="{left: `${Math.max(0, tip.left)}px`, top: `${tip.top}px`}">
          <div class="font-semibold text-slate-900">{{ nameOf.get(tip.run.task_id) || tip.run.task_id }}</div>
          <div class="mt-0.5 break-words text-slate-700">{{ describe(outcome(tip.run, now)) }}</div>
          <div class="mt-0.5 text-slate-500">{{ clock(tip.run.created_at) }} · {{ tookOf(tip.run) }}</div>
        </div>
      </div>
    </section>

    <div class="mb-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
      <section class="min-w-0 rounded-lg border border-slate-200 p-4">
        <h2 class="mb-2 text-sm font-semibold text-slate-900">{{ $t('进行中') }}</h2>
        <p v-if="!active.length" class="py-3 text-sm text-slate-500">{{ $t('当前空闲') }}</p>
        <ul v-else class="max-h-64 overflow-y-auto text-sm">
          <li v-for="run in active" :key="run.id" class="flex items-center gap-2 py-1">
            <span class="h-2 w-2 shrink-0 animate-pulse rounded-full motion-reduce:animate-none" :style="{background: COLORS.active}"></span>
            <span class="min-w-0 flex-1 truncate text-slate-800">{{ nameOf.get(run.task_id) || run.task_id }}</span>
            <span class="shrink-0 text-xs tabular-nums text-slate-500">{{ seconds(now - Date.parse(run.created_at)) }}</span>
          </li>
        </ul>
      </section>
      <section class="min-w-0 rounded-lg border border-slate-200 p-4">
        <div class="mb-2 flex items-center justify-between gap-2">
          <h2 class="text-sm font-semibold text-slate-900">{{ $t('即将开始') }}</h2>
          <TableFilterButton v-if="upcoming.length" :list="upcomingTable" :title="$t('即将开始')" />
        </div>
        <TableFilter v-if="upcoming.length" :list="upcomingTable" />
        <p v-if="!upcoming.length" class="py-3 text-sm text-slate-500">{{ $t('没有启用的定时计划') }}</p>
        <p v-else-if="!upcomingTable.total" class="py-3 text-sm text-slate-500">{{ $t('没有符合条件的记录') }}</p>
        <template v-else>
          <ul class="text-sm">
            <li v-for="item in upcomingTable.rows" :key="item.id" class="flex items-center gap-2 py-1">
              <span class="min-w-0 flex-1 truncate text-slate-800">{{ item.name }}</span>
              <span class="shrink-0 text-xs tabular-nums text-slate-500">{{ $t('{n} 后', {n: seconds(Number(item.at) - now)}) }}</span>
            </li>
          </ul>
          <TablePager :list="upcomingTable" />
        </template>
      </section>
    </div>

    <section class="rounded-lg border border-slate-200 p-4">
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <h2 class="mr-auto text-sm font-semibold text-slate-900">{{ $t('所有来源的最近结果') }}</h2>
        <button type="button" class="rounded-md px-3 py-1.5 text-xs transition" :aria-pressed="problemsOnly"
                :class="problemsOnly ? 'bg-red-700 text-white' : 'bg-slate-100 text-slate-700 hover:bg-slate-200'"
                @click="problemsOnly = !problemsOnly">{{ $t('只看抓不到的（{n}）', {n: problems.length}) }}</button>
        <TableFilterButton :list="sourcesTable" :title="$t('所有来源的最近结果')" />
      </div>
      <TableFilter :list="sourcesTable" />
      <p v-if="loaded && !sourcesTable.total" class="py-3 text-sm text-slate-500">{{ $t('没有符合的来源') }}</p>
      <template v-else>
        <div class="grid gap-1.5" :style="{gridTemplateColumns: `repeat(auto-fill, minmax(${problemsOnly ? 300 : 190}px, 1fr))`}">
          <button v-for="source in sourcesTable.rows" :key="source.id" type="button"
                  class="flex min-w-0 items-center gap-2 rounded-md bg-raised px-2.5 py-1.5 text-left transition hover:bg-slate-200"
                  :title="`${source.name} · ${describe(source.result)}`" @click="open(source.id)">
            <span class="h-2.5 w-2.5 shrink-0" :class="[activeTasks.has(source.id) ? 'animate-pulse motion-reduce:animate-none' : '',
                    source.result.kind === 'failed' ? 'rotate-45' : source.result.kind === 'hold' ? '' : 'rounded-full']"
                  :style="{background: activeTasks.has(source.id) ? COLORS.active : color(source.result.kind)}"></span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-xs text-slate-800">{{ source.name }}</span>
              <span class="block truncate text-[11px] text-slate-500">{{ activeTasks.has(source.id) ? $t('进行中') : describe(source.result) }}</span>
            </span>
          </button>
        </div>
        <TablePager :list="sourcesTable" />
      </template>
    </section>

    <dialog ref="dialog" class="w-[min(680px,92vw)] rounded-xl border border-slate-200 bg-white p-5 backdrop:bg-black/40" @click.self="dialog?.close()" @close="chosen = null">
      <template v-if="chosen">
        <div class="flex items-start gap-3">
          <div class="min-w-0 flex-1">
            <h2 class="text-base font-semibold text-slate-900">{{ chosen.name }}</h2>
            <p v-if="chosen.source_url" class="mt-1 break-all text-xs text-slate-500">{{ chosen.source_url }}</p>
          </div>
          <TableFilterButton v-if="history && history.length" :list="historyTable" :title="$t('运行记录')" />
          <button type="button" class="rounded-md bg-slate-100 px-3 py-1.5 text-xs text-slate-700 hover:bg-slate-200" @click="dialog?.close()">{{ $t('关闭') }}</button>
        </div>
        <div v-if="history && history.length" class="mt-3">
          <TableFilter :list="historyTable" />
        </div>
        <p v-if="historyError" class="mt-4 text-sm text-red-700">{{ $t('读取失败：{e}', {e: historyError}) }}</p>
        <p v-else-if="!history" class="mt-4 text-sm text-slate-500">{{ $t('读取中') }}</p>
        <p v-else-if="!history.length" class="mt-4 text-sm text-slate-500">{{ $t('最近没有运行') }}</p>
        <p v-else-if="!historyTable.total" class="mt-4 text-sm text-slate-500">{{ $t('没有符合条件的记录') }}</p>
        <template v-else>
          <ul class="mt-4 max-h-[55vh] overflow-y-auto text-sm">
            <li v-for="run in historyTable.rows" :key="run.id" class="flex gap-3 border-t border-slate-100 py-1.5">
              <span class="w-20 shrink-0 text-xs tabular-nums leading-5 text-slate-500">{{ clock(run.created_at) }}</span>
              <span class="mt-1.5 h-2.5 w-2.5 shrink-0 rounded-full" :style="{background: color(outcome(run, now).kind)}"></span>
              <span class="min-w-0 flex-1 break-words text-slate-800">{{ describe(outcome(run, now)) }}</span>
              <span class="shrink-0 text-xs leading-5 text-slate-500">{{ tookOf(run) }}</span>
            </li>
          </ul>
          <TablePager :list="historyTable" />
        </template>
      </template>
    </dialog>
  </Aprons>
</template>
