<!--
  - Copyright (c)   2025.2  Henry Zhao. All rights reserved.
  - From CA.
  -->

<template>
  <div ref="menuRef" class="relative">
    <button
      type="button"
      class="block rounded-full transition hover:opacity-80 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500"
      aria-haspopup="menu"
      :aria-label="$t('账户菜单')"
      :aria-expanded="menuOpen"
      @click="toggleMenu"
    >
      <SmallAvatar/>
    </button>

    <div
      v-if="menuOpen"
      class="absolute right-0 z-50 mt-2 w-72 rounded-xl border border-slate-200 bg-white p-2 shadow-lg"
      role="menu"
    >
      <div class="border-b border-slate-100 px-3 pb-3 pt-2">
        <p class="truncate text-sm font-semibold text-slate-900">{{ userName }}</p>
        <p v-if="userEmail" class="mt-1 truncate text-xs text-slate-500">{{ userEmail }}</p>
      </div>
      <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-3 py-2">
        <span class="text-sm text-slate-700">{{ $t('语言') }}</span>
        <div class="flex rounded-md bg-slate-100 p-0.5" role="group" :aria-label="$t('语言')">
          <button
            v-for="item in availableLocales"
            :key="item.code"
            type="button"
            role="menuitemradio"
            :aria-checked="locale === item.code"
            :lang="item.code"
            class="rounded px-2 py-1 text-xs transition"
            :class="locale === item.code ? 'bg-white font-medium text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'"
            @click="setLocale(item.code)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>
      <div class="flex items-center justify-between gap-3 border-b border-slate-100 px-3 py-2">
        <span class="text-sm text-slate-700">{{ $t('外观') }}</span>
        <div class="flex rounded-md bg-slate-100 p-0.5" role="group" :aria-label="$t('外观')">
          <button v-for="item in themes" :key="item.value" type="button" role="menuitemradio" :aria-checked="themeChoice === item.value"
                  class="whitespace-nowrap rounded px-2 py-1 text-xs transition"
                  :class="themeChoice === item.value ? 'bg-white font-medium text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800'"
                  @click="setTheme(item.value)">{{ $t(item.label) }}</button>
        </div>
      </div>
      <div class="mt-1 space-y-1">
        <RouterLink
          to="/aprons/profile"
          class="block rounded-md px-3 py-2 text-sm text-slate-700 transition hover:bg-slate-100"
          role="menuitem"
          @click="closeMenu"
        >
          {{ $t('个人信息') }}
        </RouterLink>
        <RouterLink
          to="/logout"
          class="block rounded-md px-3 py-2 text-sm text-red-600 transition hover:bg-red-50"
          role="menuitem"
          @click="closeMenu"
        >
          {{ $t('退出登录') }}
        </RouterLink>
      </div>
    </div>
  </div>
</template>

<script setup>
import {onBeforeUnmount, onMounted, ref} from 'vue';
import ApiService from '@/services/ApiService';
import SmallAvatar from '@/components/SmallAvatar.vue';
import { useI18n } from '@/i18n';
import { getAccessToken } from '@/utils/authStorage';
import {themeChoice, setTheme} from '@/utils/theme.js';

const themes = [{value: 'system', label: '跟随系统'}, {value: 'light', label: '浅色'}, {value: 'dark', label: '深色'}];

const { locale, setLocale, availableLocales } = useI18n();
const menuOpen = ref(false);
const menuRef = ref(null);
const userName = ref('Current user');
const userEmail = ref('');

const decodeJwtPayload = token => {
  if (!token || token.split('.').length < 2) {
    return null;
  }
  try {
    const base64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
    const padded = base64.padEnd(base64.length + ((4 - base64.length % 4) % 4), '=');
    return JSON.parse(atob(padded));
  } catch (_) {
    return null;
  }
};

const fillUserFromToken = () => {
  const token = getAccessToken();
  const payload = decodeJwtPayload(token);
  if (!payload) {
    return;
  }
  userName.value = payload.name || payload.preferred_username || payload.username || payload.sub || userName.value;
  userEmail.value = payload.email || userEmail.value;
};

const normalizeProfile = responseData => {
  if (!responseData) {
    return null;
  }
  if (Array.isArray(responseData?.results) && responseData.results.length > 0) {
    const first = responseData.results[0];
    return first?.user ? {...first, ...first.user} : first;
  }
  if (responseData?.user) {
    return {...responseData, ...responseData.user};
  }
  return responseData;
};

const fetchProfile = async () => {
  fillUserFromToken();
  try {
    const response = await ApiService.getProfile();
    const profile = normalizeProfile(response?.data);
    if (!profile) {
      return;
    }
    userName.value = profile.name || profile.username || userName.value;
    userEmail.value = profile.email || userEmail.value;
  } catch (_) {
    // Keep token-derived fallback when profile API is unavailable.
  }
};

const closeMenu = () => {
  menuOpen.value = false;
};

const toggleMenu = () => {
  menuOpen.value = !menuOpen.value;
};

const onDocumentClick = event => {
  if (!menuOpen.value || !menuRef.value) {
    return;
  }
  if (!menuRef.value.contains(event.target)) {
    closeMenu();
  }
};

const onDocumentKeydown = event => {
  if (event.key === 'Escape') {
    closeMenu();
  }
};

onMounted(() => {
  fetchProfile();
  document.addEventListener('click', onDocumentClick);
  document.addEventListener('keydown', onDocumentKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick);
  document.removeEventListener('keydown', onDocumentKeydown);
});
</script>
