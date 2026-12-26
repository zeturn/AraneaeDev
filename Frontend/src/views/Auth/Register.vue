<template>
  <div class="h-screen bg-gradient-to-r from-blue-100 via-purple-100 to-pink-100 flex justify-center items-center">
    <div class="bg-white bg-opacity-80 backdrop-blur-lg rounded-xl p-8 shadow-lg w-96">
      <h2 class="text-1xl font-semibold text-gray-700 text-left mb-2 ml-0.5 flex items-center gap-2"><BrandLogo />Araneae</h2>
      <h1 class="text-3xl font-semibold text-gray-700 text-left mb-6 ml-0.5">{{ $t('注册') }}</h1>

      <h1>
        {{ $t('此项目没有开放注册') }}
      </h1>
      <a class="text-blue-500 hover:underline" href="/login">{{ $t('《=返回登陆') }}</a>

    </div>
  </div>
</template>

<script>
import BrandLogo from '@/components/BrandLogo.vue';
import ApiService from '@/services/ApiService';
import { setAccessToken, setCsrfTokenValue } from '@/utils/authStorage';

export default {
  components: { BrandLogo },
  data() {
    return {
      username: '',
      password: '',
    };
  },
  methods: {
    login() {
      const credentials = {
        username: this.username,
        password: this.password,
      };
      ApiService.login(credentials)
          .then(response => {
            setAccessToken(response.data.access);
            setCsrfTokenValue(response.data.csrf);
            this.$router.push('/workplaces');
          })
          .catch(error => {
            console.error(error);
          });
    },
  },
};
</script>
