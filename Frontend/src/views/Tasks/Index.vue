<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - Index.vue (Global Tasks List)
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
	<Tasks>
		<div class="p-6">
			<!-- Loading state -->
			<div v-if="loading" class="text-center py-12 text-gray-400">{{ $t('加载中...') }}</div>

			<!-- Empty state -->
			<div v-else-if="tasks.length === 0" class="text-center py-12 text-gray-400">
				{{ $t('暂无任务。') }}
			</div>

			<!-- Task list -->
			<div v-else>
				<!-- Sort & Filter header -->
				<div class="mb-4 flex flex-wrap items-center justify-between gap-3">
					<div class="flex flex-wrap items-center gap-2">
						<label for="sort" class="text-sm font-medium text-gray-600">{{ $t('排序：') }}</label>
						<select
							id="sort"
							v-model="sortKey"
							class="field-input w-auto !py-2 !pr-9"
						>
							<option value="name">{{ $t('名称') }}</option>
							<option value="mode">{{ $t('模式') }}</option>
							<option value="created_at">{{ $t('创建时间') }}</option>
							<option value="updated_at">{{ $t('更新时间') }}</option>
							<option value="enabled">{{ $t('状态') }}</option>
						</select>
						<button
							class="btn-muted !py-2 px-3 text-sm"
							@click="toggleSortOrder"
						>
							{{ sortOrderLabel }}
						</button>
					</div>
					<TableFilterButton :list="taskList" :title="$t('任务')" />
				</div>

				<TableFilter :list="taskList" />

				<!-- Empty filtered state -->
				<div v-if="taskList.total === 0" class="py-12 text-center text-sm text-gray-400">
					{{ $t('没有符合条件的记录') }}
				</div>

				<!-- Cards grid -->
				<div v-else class="grid gap-6 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
					<div
						v-for="task in taskList.rows"
						:key="task.id"
						class="group rounded-xl bg-raised p-6 hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-blue-500 cursor-default"
					>
						<h3 class="font-bold text-lg text-gray-800">{{ task.name }}</h3>
						<p class="text-sm text-gray-500 mt-1">{{ task.description }}</p>
						<div class="mt-4 flex flex-wrap gap-2">
							<span class="tag-pill">
								{{ $t('模式') }}: {{ task.mode }}
							</span>
							<span class="tag-pill">
								{{ task.enabled ? $t('启用') : $t('禁用') }}
							</span>
						</div>
						<div class="mt-3 text-xs text-gray-400 space-y-0.5">
							<p>{{ $t('创建') }}: {{ task.created_at }}</p>
							<p>{{ $t('更新') }}: {{ task.updated_at }}</p>
						</div>
					</div>
				</div>

				<TablePager :list="taskList" />
			</div>

			<div v-if="error" class="mt-4 text-red-500 text-sm">{{ error }}</div>
		</div>
	</Tasks>
</template>

<script>
import ApiService from '@/services/ApiService.js';
import Tasks from '@/views/Tasks/Tasks.vue';
import { useTable } from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

export default {
	name: 'GlobalTasksIndex',
	components: { Tasks, TableFilterButton, TableFilter, TablePager },
	data() {
		return {
			tasks: [],
			loading: false,
			error: null,
			sortKey: 'name',
			sortOrder: 'asc',
			taskList: null,
		};
	},
	created() {
		this.taskList = useTable(() => this.sortedTasks, {
			filters: () => [
				{ name: 'mode', label: this.$t('模式') },
				{
					name: 'enabled',
					label: this.$t('状态'),
					get: (row) => (row.enabled ? 'true' : 'false'),
					options: [
						{ value: 'true', label: this.$t('启用') },
						{ value: 'false', label: this.$t('禁用') },
					],
				},
			],
			text: (row) => [
				row.name,
				row.description,
				row.mode,
				row.enabled ? this.$t('启用') : this.$t('禁用'),
				row.created_at,
				row.updated_at,
			].filter(Boolean).join(' '),
		});
	},
	computed: {
		sortedTasks() {
			return [...this.tasks].sort((a, b) => {
				const key = this.sortKey;
				let aVal = a[key];
				let bVal = b[key];
				if (key === 'created_at' || key === 'updated_at') {
					aVal = new Date(aVal);
					bVal = new Date(bVal);
					return this.sortOrder === 'asc' ? aVal - bVal : bVal - aVal;
				}
				if (key === 'enabled') {
					aVal = aVal ? 1 : 0;
					bVal = bVal ? 1 : 0;
					return this.sortOrder === 'asc' ? aVal - bVal : bVal - aVal;
				}
				return this.sortOrder === 'asc'
					? String(aVal).localeCompare(String(bVal))
					: String(bVal).localeCompare(String(aVal));
			});
		},
		sortOrderLabel() {
			return this.sortOrder === 'asc' ? '升序' : this.$t('降序');
		},
	},
	methods: {
		async fetchTasks() {
			this.loading = true;
			this.error = null;
			try {
				const response = await ApiService.getTasks();
				// Handle paginated or flat list response
				this.tasks = response.data.results || response.data.tasks || response.data || [];
			} catch (e) {
				console.error('Error fetching tasks:', e);
				this.error = this.$t('获取任务列表失败');
			} finally {
				this.loading = false;
			}
		},
		toggleSortOrder() {
			this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc';
		},
	},
	mounted() {
		this.fetchTasks();
	},
};
</script>