<!--
  - Copyright (c)  2025.5.24
  - Henry Zhao
  - araneae_front  -  California Beans (HollowData.com)
  - SmallAvatar.vue
  - Last Modified: 2025-05-19 22:20:07  -  Davis, CA
  -
  - All rights reserved. Unauthorized copying of this file, via any medium,
  - is strictly prohibited unless prior written permission is obtained.
  -->

<template>
  <img :src="avatarUrl" alt="" class="block h-9 w-9 shrink-0 rounded-full object-cover"/>
</template>

<script>
import ApiService from "@/services/ApiService.js"; // 引入ApiService
import defaultAvatar from "@/assets/default_avatar.svg";

export default {
	name: "SmallAvatar",
  data() {
    return {
      avatarUrl: defaultAvatar,
    };
  },
  created() {
    this.fetchAvatar();
  },
	methods: {
		fetchAvatar() {
			ApiService.getProfileAvatar()
				.then(response => {
					const avatar = response?.data?.avatar;
					if (avatar) {
						this.validateImage(avatar);
						return;
					}
					this.avatarUrl = defaultAvatar;
				})
				.catch(error => {
					if (error?.response?.status !== 404) {
						console.error("Error fetching avatar:", error);
					}
					this.avatarUrl = defaultAvatar;
				});
		},
		validateImage(url) {
			const img = new Image();
			img.src = url;
			img.onload = () => {
				this.avatarUrl = url;
			};
			img.onerror = () => {
				console.warn("Invalid image URL, using default.");
				this.avatarUrl = defaultAvatar;
			};
		}
	},



};
</script>

<style scoped>
/* 保留此处的样式，具体视觉效果由 Tailwind CSS 实现 */
</style>
