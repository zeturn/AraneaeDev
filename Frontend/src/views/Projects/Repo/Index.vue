<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - Index.vue
  - Last Modified: 2025-05-22 21:04:50  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
	<Project>
		<Repo>
			<section class="surface-panel repo-panel-flat space-y-4">
				<header v-if="notice || repos.length > 0" class="flex flex-wrap items-center justify-between gap-3">
					<span class="text-sm text-slate-500">{{ notice }}</span>
					<TableFilterButton v-if="repos.length > 0" :list="repoList" :title="$t('版本仓库')" />
				</header>
				<TableFilter v-if="repos.length > 0" :list="repoList" />
				<div v-if="repos.length === 0" class="py-6 text-sm text-slate-500">{{ $t('暂无版本，请先上传构建产物。') }}</div>
				<div v-else-if="repoList.total === 0" class="py-6 text-sm text-slate-500">{{ $t('没有符合条件的记录') }}</div>
				<template v-else>
					<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
						<article v-for="repo in repoList.rows" :key="repo.id || repo.version_hash" class="surface-card repo-card-flat space-y-3">
							<div class="space-y-1">
								<h3 class="text-base font-semibold text-slate-900">{{ repo.file_name || repo.version_hash }}</h3>
								<p class="text-xs text-slate-500">Version ID: {{ repo.id || repo.version_hash }}</p>
							</div>
							<div class="flex flex-wrap gap-2">
								<span class="tag-pill">hash: {{ repo.version_hash || '-' }}</span>
								<span class="tag-pill">{{ $t('发布时间') }}: {{ formatDate(repo.release_date) }}</span>
							</div>
							<div class="flex flex-wrap gap-2 pt-1">
								<button class="btn-muted" @click="renameVersion(repo)">{{ $t('重命名') }}</button>
								<router-link class="btn-muted" :to="`/aprons/projects/${projectId}/versions/${repo.id || repo.version_hash}/settings`">{{ $t('设置') }}</router-link>
								<button class="btn-danger" @click="removeVersion(repo)">{{ $t('删除') }}</button>
							</div>
						</article>
					</div>
					<TablePager :list="repoList" />
				</template>
			</section>
		</Repo>
	</Project>
</template>

<script>
import ApiService from '@/services/ApiService';
import Project from "@/views/Projects/Project.vue";
import Repo from "@/views/Projects/Repo/Repo.vue";
import { useTable } from '@/composables/useTable.js';
import TableFilterButton from '@/components/TableFilterButton.vue';
import TableFilter from '@/components/TableFilter.vue';
import TablePager from '@/components/TablePager.vue';

export default {
	components: { Repo, Project, TableFilterButton, TableFilter, TablePager },
	data() {
		return {
			projectId: this.$route.params.id,
			repos: [],
			notice: '',
			repoList: null,
		};
	},
	methods: {
		formatDate(value) {
			if (!value) {
				return '-';
			}
			return new Date(value).toLocaleString();
		},
		async fetchRepos() {
			try {
				const response = await ApiService.getReposFromProject(this.projectId);
				this.repos = response.data.versions;
				this.notice = '';
			} catch (error) {
				console.error(this.$t("获取仓库列表失败:"), error);
				this.notice = this.$t('获取版本列表失败');
			}
		},
		async renameVersion(repo) {
			const currentName = repo.file_name || repo.version_hash || '';
			const nextName = window.prompt(this.$t('输入新的版本名称（file_name）'), currentName);
			if (nextName === null) {
				return;
			}
			const name = nextName.trim();
			if (!name) {
				this.notice = this.$t('版本名称不能为空');
				return;
			}
			try {
				await ApiService.updateProjectVersion(this.projectId, repo.id || repo.version_hash, {file_name: name});
				this.notice = this.$t('版本名称已更新');
				await this.fetchRepos();
			} catch (error) {
				console.error('rename version failed:', error);
				this.notice = error?.response?.data?.detail || this.$t('更新版本失败');
			}
		},
		async removeVersion(repo) {
			if (!window.confirm(`确认删除版本 ${repo.file_name || repo.version_hash} ?`)) {
				return;
			}
			try {
				await ApiService.deleteProjectVersion(this.projectId, repo.id || repo.version_hash);
				this.notice = this.$t('版本已删除');
				await this.fetchRepos();
			} catch (error) {
				console.error('delete version failed:', error);
				this.notice = error?.response?.data?.detail || this.$t('删除版本失败');
			}
		},
	},
	created() {
		this.repoList = useTable(() => this.repos, {
			text: (repo) => [repo.id, repo.file_name, repo.version_hash, this.formatDate(repo.release_date)].filter(Boolean).join(' '),
		});
		this.fetchRepos();
	}
};
</script>

<style scoped>
.repo-panel-flat {
	box-shadow: none;
	margin: 0;
	padding: 0;
}

.repo-card-flat {
	background-color: var(--field-bg);
	box-shadow: none;
}
</style>
