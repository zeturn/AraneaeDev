<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - Index.vue
  - Last Modified: 2025-05-22 21:03:37  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
	<Project>
		<Distribute>
			<div class="flex flex-wrap items-center justify-between gap-2 mb-4">
				<h2 class="text-lg font-semibold text-gray-700">{{ $t('分发记录') }}</h2>
				<div class="flex items-center gap-2">
					<TableFilterButton v-if="sourceDistribution.length" :list="distList" :title="$t('分发记录')" />
					<button
						class="border border-indigo-300 text-indigo-600 rounded py-2 px-4 hover:bg-indigo-50"
						@click="showObjectaryPicker = true"
					>
						{{ $t('从 Objectary 导入') }}
					</button>
				</div>
			</div>
			<TableFilter v-if="sourceDistribution.length" :list="distList" />
			<div class="overflow-x-auto">
				<table class="bg-white rounded-lg overflow-hidden">
					<thead>
					<tr class="bg-gray-100 text-gray-600 uppercase text-sm leading-normal">
						<th class="py-3 px-6 text-left">ID</th>
						<th class="py-3 px-6 text-left">Version Hash</th>
						<th class="py-3 px-6 text-left">Project Name</th>
						<th class="py-3 px-6 text-left">Deployed At</th>
						<th class="py-3 px-6 text-left">Is Active</th>
						<th class="py-3 px-6 text-left">Node</th>
						<th class="py-3 px-6 text-left">Project</th>
						<th class="py-3 px-6 text-left">Version</th>
					</tr>
					</thead>
					<tbody class="text-gray-600 text-sm font-light">
					<tr v-for="item in distList.rows" :key="item.id"
					    class="border-b border-gray-200 hover:bg-gray-100">
						<td class="py-3 px-6 text-left whitespace-nowrap">{{ item.id }}</td>
						<td class="py-3 px-6 text-left">{{ item.version_hash }}</td>
						<td class="py-3 px-6 text-left">{{ item.project_name }}</td>
						<td class="py-3 px-6 text-left">{{ formatDeployedAt(item.deployed_at) }}</td>
						<td class="py-3 px-6 text-left">{{ item.is_active ? 'Yes' : 'No' }}</td>
						<td class="py-3 px-6 text-left">{{ item.node }}</td>
						<td class="py-3 px-6 text-left">{{ item.project }}</td>
						<td class="py-3 px-6 text-left">{{ item.version }}</td>
					</tr>
					<tr v-if="sourceDistribution.length && distList.total === 0">
						<td colspan="8" class="py-6 px-6 text-center text-sm text-gray-500">{{ $t('没有符合条件的记录') }}</td>
					</tr>
					</tbody>
				</table>
			</div>
			<TablePager :list="distList" />
		</Distribute>
		<ObjectaryFilePicker
			:project-id="project_id"
			:visible="showObjectaryPicker"
			@close="showObjectaryPicker = false"
			@imported="onObjectaryImported"
		/>
	</Project>
</template>

<script>
import ApiService from "@/services/ApiService.js";
import Project from "@/views/Projects/Project.vue";
import Distribute from "@/views/Projects/Distribute/Distribute.vue";
import ObjectaryFilePicker from "@/components/ObjectaryFilePicker.vue";
import EventBus from '@/utils/event-bus'
import { useTable } from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

export default {
	components: {
		Project,
		Distribute,
		ObjectaryFilePicker,
		TableFilterButton,
		TableFilter,
		TablePager,
	},
	data() {
		return {
			project_id: this.$route.params.id,
			sourceDistribution: [],
			showObjectaryPicker: false,
			distList: null,
		};
	},
	created() {
		this.distList = useTable(() => this.sourceDistribution, {
			filters: () => [
				{
					name: 'is_active',
					label: this.$t('状态'),
					get: (row) => (row.is_active ? 'true' : 'false'),
					options: [
						{ value: 'true', label: 'Yes' },
						{ value: 'false', label: 'No' },
					],
				},
				{ name: 'node', label: this.$t('节点') },
			],
			text: (row) => [
				row.id,
				row.version_hash,
				row.project_name,
				this.formatDeployedAt(row.deployed_at),
				row.is_active ? 'Yes' : 'No',
				row.node,
				row.project,
				row.version,
			].filter(Boolean).join(' '),
		});
		this.fetchSourceDistribution();
	},
	methods: {
		formatDeployedAt(value) {
			if (!value) return '-';
			const date = new Date(value);
			return Number.isNaN(date.getTime()) ? String(value) : date.toLocaleString();
		},
		async fetchSourceDistribution() {
			try {
				const response = await ApiService.SourceDistributionList(this.project_id);
				this.sourceDistribution = response.data;
			} catch (error) {
				console.error('Error fetching source distribution:', error);
			}
		},

		/**
		 * 处理从 Objectary 导入成功
		 * Handle successful import from Objectary
		 */
		onObjectaryImported(version) {
			EventBus.emit('notify', {
				type: 'success',
				title: this.$t('导入成功'),
				message: this.$t('已从 Objectary 导入新版本：') + (version?.file_name || '')
			});
		},
	}
};
</script>

<style scoped>
/* Add any additional styling here */
</style>