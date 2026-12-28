<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - ApronsTeams.vue
  - Last Modified: 2025-05-22 20:50:58  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<script lang="ts" setup>import { useI18n } from '@/i18n';
const { t } = useI18n();

import {ref, onMounted} from 'vue';
import ApiService from '@/services/ApiService.js';
import Aprons from "@/views/Aprons/Aprons.vue";
import {useTable} from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

interface Team {
  id: number;
  name: string;
  description: string;
  role?: string | null;
}

const teams = ref<Team[]>([]);
const notice = ref('');

const teamList = useTable(teams, {
  filters: () => [
    { name: 'role', label: t('角色'), get: (team: Team) => team.role || 'member' },
  ],
  text: (team: Team) => [team.id, team.name, team.description, team.role || 'member'].filter(Boolean).join(' '),
});

const fetchTeams = async () => {
  try {
	  const response = await ApiService.getMyTeams();
	  teams.value = Array.isArray(response?.data?.results) ? response.data.results : [];
	  notice.value = '';
  } catch (error) {
		console.error('Error fetching teams:', error);
		notice.value = t('加载团队失败');
  }
};

onMounted(() => {
  fetchTeams();
});
</script>

<template>
	<Aprons>
		<div class="mb-6 flex items-center gap-2">
			<h1 class="m-2 text-3xl text-gray-500">{{ $t('团队') }}</h1>
			<div v-if="teams.length" class="ml-auto flex items-center gap-2">
				<TableFilterButton :list="teamList" :title="$t('团队')" />
				<RouterLink
					class="btn-primary"
					to="/aprons/teams/create">{{ $t('创建团队') }}
				</RouterLink>
			</div>
		</div>
		<div v-if="notice" class="mb-2 text-sm text-slate-500">{{ notice }}</div>
		<template v-if="teams.length">
			<TableFilter :list="teamList" />
			<div v-if="teamList.total === 0" class="py-12 text-center text-sm text-gray-500">
				{{ $t('没有符合条件的记录') }}
			</div>
			<div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
				<div
					v-for="team in teamList.rows"
					:key="team.id"
					class="team-card transition-all hover:bg-[#e9eff6]"
				>
					<RouterLink :to="`/aprons/teams/${team.id}`" class="flex h-full flex-col">
						<div class="flex items-center justify-between">
							<h2 class="text-xl font-bold text-gray-800">{{ team.name || $t('未命名团队') }}</h2>
							<span
								class="tag-pill"
							>
								{{ team.role || 'member' }}
							</span>
						</div>
						<p class="mt-2 flex-1 text-gray-600">
							{{ team.description || $t('暂无描述') }}
						</p>
						<div class="mt-4 flex items-center justify-between text-sm text-gray-500">
							<span>ID: {{ team.id }}</span>
							<RouterLink class="btn-muted" :to="`/aprons/teams/${team.id}/settings`">{{ $t('设置') }}</RouterLink>
						</div>
					</RouterLink>
				</div>
			</div>
			<TablePager :list="teamList" />
		</template>
		<div v-else class="flex h-full flex-col items-center justify-center">
			<p class="text-gray-500 text-lg">{{ $t('还没有团队') }}</p>
			<RouterLink
				class="btn-primary mt-4"
				to="/aprons/teams/create"
			>
				{{ $t('创建团队') }}
			</RouterLink>
		</div>
	</Aprons>
</template>


<style scoped>

</style>
