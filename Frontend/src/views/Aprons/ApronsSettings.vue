<!--
  - Copyright (c)  2025.5.3
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - ApronsSettings.vue
  - Last Modified: 2025-05-03 14:41:45  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->


<script lang="ts" setup>
import {ref, onMounted} from 'vue';
import ApiService from '@/services/ApiService.js';
import Aprons from "@/views/Aprons/Aprons.vue";
</script>

<template>
	<Aprons>
		<h1 class="text-gray-500 text-3xl m-4">
			{{ $t('设置') }}
		</h1>

	</Aprons>
</template>


<style scoped>

</style>