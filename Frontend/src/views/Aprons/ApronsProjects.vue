<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - ApronsProjects.vue
  - Last Modified: 2025-05-19 21:17:11  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<script lang="ts" setup>import { useI18n } from '@/i18n';
const { t } = useI18n();

import {ref, onMounted} from 'vue';
import ApiService from '@/services/ApiService';
import Aprons from "@/views/Aprons/Aprons.vue";
import {useTable} from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

// 定义项目数据的类型接口
interface Project {
  id: number; // 假设每个项目都有一个唯一的ID
  name: string;
  description: string | null;
  language: string;
  created_at: string;
  updated_at: string;
}

// 定义项目列表和加载状态
const projects = ref<Project[]>([]);
const isLoading = ref(false);
const errorMessage = ref<string | null>(null);

const projectList = useTable(projects, {
  filters: () => [
    { name: 'language', label: t('语言') },
  ],
  text: (project: Project) => [
    project.id,
    project.name,
    project.description,
    project.language,
    project.created_at,
    project.updated_at,
  ].filter(Boolean).join(' '),
});

// 获取项目的函数
const fetchProjects = async () => {
  isLoading.value = true;
  errorMessage.value = null;
  try {
	  const response = await ApiService.getMyProjects();
	  const payload = response?.data;
    projects.value = Array.isArray(payload)
		? payload
		: (Array.isArray(payload?.results) ? payload.results : []);
  } catch (error: any) {
    errorMessage.value = error.message || t('无法加载项目');
  } finally {
    isLoading.value = false;
  }
};

// 组件挂载时调用fetchProjects
onMounted(() => {
  fetchProjects();
});
</script>

<template>
  <Aprons>
    <div class="mb-4 flex flex-row items-center justify-between gap-3">
      <h1 class="text-3xl font-semibold text-gray-500">{{ $t('项目') }}</h1>
      <TableFilterButton v-if="!isLoading && !errorMessage && projects.length" :list="projectList" :title="$t('项目')" />
    </div>
    <div v-if="isLoading" class="text-center py-4">
      <div class="animate-spin rounded-full h-10 w-10 border-t-2 border-b-2 border-gray-800"></div>
      <p class="mt-2 text-gray-500">{{ $t('正在加载项目...') }}</p>
    </div>

    <div v-else-if="errorMessage" class="text-center text-red-500 text-lg font-medium">
      {{ errorMessage }}
    </div>

    <div v-else>
      <TableFilter v-if="projects.length" :list="projectList" />
      <div v-if="projects.length && projectList.total === 0" class="py-12 text-center text-sm text-gray-500">
        {{ $t('没有符合条件的记录') }}
      </div>
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div v-for="project in projectList.rows" :key="project.id"
             class="surface-card">
          <RouterLink :to="`/aprons/projects/${project.id}`">
            <h2 class="text-xl font-semibold text-gray-700">{{ project.name }}</h2>
            <p class="text-sm text-gray-600 mt-2">{{ $t('描述') }}: {{ project.description || $t('无描述') }}</p>
            <div class="flex flex-wrap items-center gap-4 mt-4">
              <span class="tag-pill">{{ $t('语言') }}: {{
                  project.language
                }}</span>
            </div>
            <div class="mt-4 text-sm text-gray-500">
              <p>{{ $t('创建于') }}: {{ project.created_at }}</p>
              <p>{{ $t('更新于') }}: {{ project.updated_at }}</p>
            </div>

          </RouterLink>
        </div>
      </div>
      <TablePager :list="projectList" />
    </div>
  </Aprons>
</template>

<style scoped>
/* 你可以在这里添加额外的样式 */
</style>
