<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - Index.vue
  - Last Modified: 2025-05-19 17:29:03  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
	<Workplace>
		<div class="mx-auto w-full max-w-5xl px-4 pb-10">
			<div class="bg-white rounded-2xl p-5 md:p-6 workplace-logs space-y-4 overflow-hidden">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<h2 class="text-2xl font-semibold">{{ $t('工作区日志记录 Task Records') }}</h2>
				<div class="flex items-center gap-3">
					<div class="text-sm text-gray-500">{{ $t('共 {n} 条', { n: count }) }}</div>
					<TableFilterButton :list="recordList" :title="$t('运行记录')" />
				</div>
			</div>
			<TableFilter :list="recordList" />
			<div class="max-h-[68vh] overflow-auto rounded-xl border border-gray-200">
				<table class="min-w-[1180px] w-full divide-gray-200 table-auto">
					<thead class="bg-gray-50">
					<tr>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Run ID</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Task ID</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Status</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Result</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Created At</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Updated At</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Node</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Project</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Version</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Schedule</th>
						<th class="px-4 py-2 text-left text-sm font-medium text-gray-500 uppercase tracking-wider">Actions</th>
					</tr>
					</thead>
					<tbody class="bg-white divide-y divide-gray-200">
					<tr v-for="(record, idx) in recordList.rows" :key="record.id || `${record.task_id}-${idx}`" class="hover:bg-gray-50">
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<ShortUuidLink
								:value="record.id"
								:to="buildRunLink(record)"
							/>
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<ShortUuidLink
								:value="record.task_id"
								:to="buildTaskLink(record.task_id)"
							/>
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">{{ record.task_status || '-' }}</td>
						<td class="px-4 py-3 text-sm text-gray-700 max-w-[240px]" :title="getResultTooltip(record.task_result)">
							{{ summarizeResult(record.task_result) }}
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">{{ formatDate(record.task_created_at) }}</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">{{ formatDate(record.task_updated_at) }}</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">{{ record.node || '-' }}</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<ShortUuidLink
								:value="record.project_id || record.project"
								:to="buildProjectLink(record.project_id || record.project)"
							/>
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<ShortUuidLink
								:value="record.version_id || record.version"
								:to="buildVersionLink(record.version_id || record.version, record.project_id)"
							/>
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<ShortUuidLink
								:value="record.schedule_id || record.schedule"
								:to="buildScheduleLink(record.schedule_id || record.schedule)"
							/>
						</td>
						<td class="px-4 py-3 text-sm text-gray-700 whitespace-nowrap">
							<div class="flex flex-wrap gap-2">
								<button class="rounded bg-slate-900 px-3 py-1 text-xs text-white" :disabled="!hasOutput(record)" @click="openOutput(record)">
									{{ $t('查看输出') }}
								</button>
								<button class="rounded border border-slate-300 px-3 py-1 text-xs text-slate-700" :disabled="!record.task_id" @click="openTaskRuns(record.task_id)">
									{{ $t('历史页面') }}
								</button>
							</div>
						</td>
					</tr>
					<tr v-if="records.length === 0">
						<td colspan="11" class="px-4 py-6 text-center text-sm text-gray-500">{{ $t('暂无运行记录') }}</td>
					</tr>
					<tr v-else-if="recordList.total === 0">
						<td colspan="11" class="px-4 py-6 text-center text-sm text-gray-500">{{ $t('没有符合条件的记录') }}</td>
					</tr>
					</tbody>
				</table>
			</div>

			<TablePager :list="recordList" />

			<div v-if="selectedRecord" class="rounded-xl border border-slate-200 bg-slate-50 p-4 space-y-3">
				<div class="flex items-center justify-between">
					<div class="text-sm text-slate-700">
						<span class="font-medium">Run ID:</span> {{ selectedRecord.id || '-' }}
						<span class="ml-4 font-medium">{{ $t('状态:') }}</span> {{ selectedRecord.task_status || '-' }}
					</div>
					<button class="rounded border border-slate-300 px-2 py-1 text-xs text-slate-700" @click="closeOutput">{{ $t('关闭') }}</button>
				</div>
				<pre class="max-h-[360px] overflow-auto rounded bg-slate-950 p-4 text-xs text-slate-100 whitespace-pre-wrap">{{ selectedOutput }}</pre>
			</div>
			</div>
		</div>
	</Workplace>
</template>

<script>
import ApiService from '@/services/ApiService.js'; // 引入 ApiService
import ShortUuidLink from '@/components/ShortUuidLink.vue';
import Workplace from '@/views/Workplaces/Workplace.vue'; // 引入 Workplace 模板
import { useTable } from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

/**
 * 工作区任务日志视图组件
 * Workplace Task Records View Component
 */
export default {
	name: 'WorkplaceTaskRecords',
	components: { Workplace, ShortUuidLink, TableFilterButton, TableFilter, TablePager },
	data() {
		return {
			records: [], // 日志记录列表 / Task records list
			count: 0, // 日志总数 / Total count of records
			selectedRecord: null,
			resultPreviewMaxChars: 120,
			recordList: null,
		};
	},
	computed: {
		selectedOutput() {
			if (!this.selectedRecord) {
				return '';
			}
			const out = this.selectedRecord.run_output || this.selectedRecord.task_result || '';
			return typeof out === 'string' && out.trim() !== '' ? out : this.$t('暂无输出');
		}
	},
	created() {
		this.recordList = useTable(() => this.records, {
			filters: () => [
				{ name: 'task_status', label: this.$t('状态') },
				{ name: 'node', label: this.$t('节点') },
			],
			text: (row) => [
				row.id,
				row.task_id,
				row.task_status,
				this.normalizeResultText(row.task_result),
				this.formatDate(row.task_created_at),
				this.formatDate(row.task_updated_at),
				row.node,
				row.project_id,
				row.project,
				row.version_id,
				row.version,
				row.schedule_id,
				row.schedule,
			].filter(Boolean).join(' '),
		});
		this.fetchTaskRecords();
	},
	methods: {
		// 获取工作区ID
		// Get workplace ID from route parameters
		getWorkplaceIdFromURL() {
			return this.$route.params.id;
		},

		// 获取日志数据
		// Fetch log data for the workplace
		async fetchTaskRecords() {
			const workplaceId = this.getWorkplaceIdFromURL();
			try {
				const response = await ApiService.getWorkplaceTaskRecords(workplaceId);
				this.records = Array.isArray(response?.data?.records) ? response.data.records : [];
				this.count = Number(response?.data?.count) || this.records.length;
				if (this.selectedRecord) {
					const next = this.records.find(item => item.id === this.selectedRecord.id);
					this.selectedRecord = next || null;
				}
			} catch (error) {
				console.error(this.$t('获取工作区日志数据时出错:'), error);
			}
		},
		hasOutput(record) {
			const out = record?.run_output || record?.task_result || '';
			return typeof out === 'string' && out.trim() !== '';
		},
		normalizeResultText(result) {
			if (result === null || result === undefined || result === '') {
				return '';
			}
			let raw = '';
			if (typeof result === 'string') {
				raw = result;
			} else {
				try {
					raw = JSON.stringify(result);
				} catch (_) {
					raw = String(result);
				}
			}
			return raw.replace(/\s+/g, ' ').trim();
		},
		summarizeResult(result) {
			const text = this.normalizeResultText(result);
			if (!text) {
				return '-';
			}
			if (text.length <= this.resultPreviewMaxChars) {
				return text;
			}
			return `${text.slice(0, this.resultPreviewMaxChars)}...`;
		},
		getResultTooltip(result) {
			const text = this.normalizeResultText(result);
			if (!text || text.length <= this.resultPreviewMaxChars) {
				return '';
			}
			return text;
		},
		openOutput(record) {
			this.selectedRecord = record;
		},
		closeOutput() {
			this.selectedRecord = null;
		},
		openTaskRuns(taskId) {
			if (!taskId) {
				return;
			}
			const workplaceId = this.getWorkplaceIdFromURL();
			this.$router.push(`/aprons/workplaces/${workplaceId}/tasks/${taskId}/runs`);
		},
		isUuid(value) {
			if (!value) {
				return false;
			}
			const text = String(value).trim();
			return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(text)
				|| /^[0-9a-f]{32}$/i.test(text);
		},
		buildTaskLink(taskId) {
			if (!this.isUuid(taskId)) {
				return '';
			}
			const workplaceId = this.getWorkplaceIdFromURL();
			return `/aprons/workplaces/${workplaceId}/tasks/${taskId}/settings`;
		},
		buildRunLink(record) {
			if (!this.isUuid(record?.id) || !this.isUuid(record?.task_id)) {
				return '';
			}
			const workplaceId = this.getWorkplaceIdFromURL();
			return `/aprons/workplaces/${workplaceId}/tasks/${record.task_id}/runs?runId=${record.id}`;
		},
		buildProjectLink(projectId) {
			if (!this.isUuid(projectId)) {
				return '';
			}
			return `/aprons/projects/${projectId}`;
		},
		buildVersionLink(versionId, projectId) {
			if (!this.isUuid(versionId) || !this.isUuid(projectId)) {
				return '';
			}
			return `/aprons/projects/${projectId}/versions/${versionId}/settings`;
		},
		buildScheduleLink(scheduleId) {
			if (!this.isUuid(scheduleId)) {
				return '';
			}
			return `/aprons/schedule/${scheduleId}`;
		},

		/**
		 * 格式化日期
		 * Format date string to readable format
		 * @param {string} dateString ISO 格式日期字符串 / ISO date string
		 * @returns {string} 本地化日期字符串 / Localized date string
		 */
		formatDate(dateString) {
			if (!dateString) {
				return '-';
			}
			const options = {year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: 'numeric'};
			const date = new Date(dateString);
			if (Number.isNaN(date.getTime())) {
				return '-';
			}
			return date.toLocaleString(undefined, options);
		}
	}
};
</script>
