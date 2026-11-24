<script setup lang="ts">
import { login } from "@/api/login";
import router from "~/src/router";
import { useI18n } from "vue-i18n";
import { useTheme } from "vuetify";
import { getLoginAppearance } from "./loginAppearance";

const theme = useTheme();
const loginAppearance = computed(() =>
  getLoginAppearance(theme.global.current.value.dark)
);

const isLoading = ref(false);
const refLoginForm = ref();
const account = ref("");
const password = ref("");
const showPassword = ref(false);
const { t } = useI18n();
const required = (value: string) => !!value || t("common.required");

const handleLogin = async () => {
  if (isLoading.value) return;
  isLoading.value = true;
  try {
    if (!(await refLoginForm.value.validate()).valid) return;
    const { code, data } = await login({ account: account.value, password: password.value });
    if (code === 0 && data) {
      localStorage.setItem("token", data.token);
      localStorage.setItem("role", String(data.role));
      localStorage.setItem("name", data.username);
      await router.push("/");
    }
  } catch {
    // The API interceptor displays login errors.
  } finally {
    isLoading.value = false;
  }
};
</script>
<template>
  <v-card :color="loginAppearance.cardColor" class="pa-3 ma-3" elevation="3">
    <v-card-title class="my-4 text-h4">
      <span class="flex-fill"> GPM </span>
    </v-card-title>
    <!-- sign in form -->

    <v-card-text>
      <v-form ref="refLoginForm" class="text-left" @submit.prevent="handleLogin">
        <v-text-field ref="refAccount" v-model="account" :rules="[required]" autocomplete="username" :label="$t('login.account')"
          density="default" variant="underlined" color="primary" :bg-color="loginAppearance.fieldColor" name="username" outlined
          validateOn="blur" placeholder=""></v-text-field>
        <v-text-field ref="refPassword" v-model="password" :append-inner-icon="showPassword ? 'mdi-eye' : 'mdi-eye-off'"
          :type="showPassword ? 'text' : 'password'" :rules="[required]" autocomplete="current-password"
          :label="$t('login.password')" placeholder="" density="default" variant="underlined" color="primary"
          :bg-color="loginAppearance.fieldColor" name="password" outlined validateOn="blur"
          @click:append-inner="showPassword = !showPassword"></v-text-field>
        <v-btn :loading="isLoading" :disabled="isLoading" block size="x-large" color="primary"
          type="submit" class="mt-2">{{ $t("login.button") }}</v-btn>

      </v-form></v-card-text>
  </v-card>
</template>
