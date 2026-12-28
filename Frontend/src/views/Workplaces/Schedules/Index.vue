<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - Index.vue
  - Last Modified: 2025-05-22 20:30:15  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
	<Workplace>
		<Schedules>
			<div v-if="actionError" class="m-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
				{{ actionError }}
			</div>
			<!-- Empty‑state message -->
			<div v-if="schedules.length === 0" class="py-12 text-center text-gray-500">
				{{ $t('没有可用的计划。') }}
			</div>

			<div v-else class="space-y-4">
				<div class="flex items-center justify-end">
					<TableFilterButton :list="scheduleList" :title="$t('计划')" />
				</div>
				<TableFilter :list="scheduleList" />

				<div v-if="scheduleList.total === 0" class="py-12 text-center text-sm text-gray-500">
					{{ $t('没有符合条件的记录') }}
				</div>

				<!-- Schedule cards grid -->
				<div v-else class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-3">
					<div
						v-for="schedule in scheduleList.rows"
						:key="schedule.id"
						class="group rounded-xl bg-raised p-6 hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-blue-500"
					>
						<RouterLink :to="`/aprons/schedule/${schedule.id}`" class="block">
							<!-- Title -->
							<h2 class="truncate text-xl font-bold text-gray-800 group-hover:text-blue-600">
								{{ schedule.name }}
							</h2>

							<!-- Meta chips -->
							<div class="mt-4 flex flex-wrap gap-2">
								<!-- ID chip -->
								<span class="tag-pill">
									{{ schedule.id }}
								</span>
								<!-- Enabled / Disabled chip -->
								<span class="tag-pill">
									{{ schedule.enabled ? $t('已启用') : $t('已禁用') }}
								</span>
							</div>


							<!-- Description -->
							<p class="mt-1 line-clamp-2 text-sm text-gray-600">
								{{ schedule.description }}
							</p>

							<!-- Timestamps -->
							<div class="mt-4 space-y-1 text-xs text-gray-500">
								<div>{{ $t('创建') }}: {{ schedule.created_at }}</div>
								<div>{{ $t('更新') }}: {{ schedule.updated_at }}</div>
							</div>
						</RouterLink>

						<div class="mt-4 flex items-center gap-2">
							<button
								class="btn-ghost px-3 py-1.5 text-sm font-medium"
								:style="{ color: schedule.enabled ? 'var(--schedule-state-a)' : 'var(--schedule-state-b)' }"
								:disabled="isBusy(schedule.id)"
								@click="toggleScheduleEnabled(schedule)"
							>
								{{ isBusy(schedule.id) ? $t('处理中...') : (schedule.enabled ? $t('停用') : $t('启用')) }}
							</button>
							<button
								class="btn-danger px-3 py-1.5 text-sm font-medium"
								:disabled="isBusy(schedule.id)"
								@click="deleteSchedule(schedule)"
							>
								{{ $t('删除') }}
							</button>
						</div>
					</div>
				</div>

				<TablePager :list="scheduleList" />
			</div>
		</Schedules>
	</Workplace>
</template>


<script>
import ApiService from "@/services/ApiService.js"; // 引入ApiService
import Schedules from "@/views/Workplaces/Schedules/Schedules.vue";
import Workplace from "@/views/Workplaces/Workplace.vue";
import { useTable } from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

export default {
  components: { Workplace, Schedules, TableFilterButton, TableFilter, TablePager },
  data() {
    return {
      schedules: [],  // 存储workplace的日程
		actionError: '',
		busyScheduleId: '',
		scheduleList: null,
    };
  },
  created() {
    this.scheduleList = useTable(() => this.schedules, {
      filters: () => [
        {
          name: 'enabled',
          label: this.$t('状态'),
          get: (row) => (row.enabled ? 'true' : 'false'),
          options: [
            { value: 'true', label: this.$t('已启用') },
            { value: 'false', label: this.$t('已禁用') },
          ],
        },
      ],
      text: (row) => [
        row.id,
        row.name,
        row.description,
        row.enabled ? this.$t('已启用') : this.$t('已禁用'),
        row.created_at,
        row.updated_at,
      ].filter(Boolean).join(' '),
    });
  },
  methods: {
    getWorkplaceIdFromURL() {
      return this.$route.params.id;
    },
    async fetchWorkplaceSchedule() {
      const workplaceId = this.getWorkplaceIdFromURL(); // 获取workplaceId
      try {
	      const response = await ApiService.getWorkplaceSchedules(workplaceId); // 调用ApiService的方法
        this.schedules = response.data; // 假设返回的数据在response.data中
      } catch (error) {
        console.error("Error fetching workplace schedule:", error);
      }
    },
		isBusy(scheduleId) {
			return this.busyScheduleId === scheduleId;
		},
		async toggleScheduleEnabled(schedule) {
			if (!schedule?.id || this.isBusy(schedule.id)) {
				return;
			}
			this.actionError = '';
			this.busyScheduleId = schedule.id;
			const targetEnabled = !schedule.enabled;
			try {
				const response = targetEnabled
					? await ApiService.enableSchedule(schedule.id)
					: await ApiService.disableSchedule(schedule.id);
				const updated = response?.data;
				schedule.enabled = typeof updated?.enabled === 'boolean' ? updated.enabled : targetEnabled;
				schedule.updated_at = updated?.updated_at || schedule.updated_at;
			} catch (error) {
				this.actionError = error?.response?.data?.message || this.$t('更新计划状态失败');
			}
			this.busyScheduleId = '';
		},
		async deleteSchedule(schedule) {
			if (!schedule?.id || this.isBusy(schedule.id)) {
				return;
			}
			if (!window.confirm(`确定删除计划 ${schedule.name || schedule.id} 吗？`)) {
				return;
			}
			this.actionError = '';
			this.busyScheduleId = schedule.id;
			try {
				await ApiService.deleteSchedule(schedule.id);
				this.schedules = this.schedules.filter(item => item.id !== schedule.id);
			} catch (error) {
				this.actionError = error?.response?.data?.message || this.$t('删除计划失败');
			}
			this.busyScheduleId = '';
		},
  },
  mounted() {
    this.fetchWorkplaceSchedule(); // 在组件加载时调用fetchWorkplaceSchedule方法
  },
};
</script>
