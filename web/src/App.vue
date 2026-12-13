<script setup lang="ts">
import { NConfigProvider, NMessageProvider, darkTheme, zhCN, dateZhCN, type GlobalThemeOverrides } from 'naive-ui'
import { computed } from 'vue'
import { useSettingsStore } from '@/stores/settings'

const settingsStore = useSettingsStore()
const theme = computed(() => settingsStore.darkMode ? darkTheme : null)
const overrides = computed<GlobalThemeOverrides>(() => {
  const dark = settingsStore.darkMode
  return {
    common: {
      fontFamily: '"Segoe UI", "PingFang SC", "Microsoft YaHei", system-ui, sans-serif',
      borderRadius: '7px',
      borderRadiusSmall: '5px',
      primaryColor: dark ? '#66e2c7' : '#087767',
      primaryColorHover: dark ? '#88f1d9' : '#0c8876',
      primaryColorPressed: dark ? '#45cfae' : '#056354',
      primaryColorSuppl: dark ? '#57cdb4' : '#077869',
      textColor1: dark ? '#eaf1f7' : '#172d42',
      textColor2: dark ? '#cedce7' : '#344b60',
      textColor3: dark ? '#9eb2c2' : '#5b7085',
      placeholderColor: dark ? '#93aaba' : '#667c90',
      cardColor: dark ? '#192934' : '#fff',
      borderColor: dark ? '#364957' : '#d9e2ea',
      dividerColor: dark ? '#324452' : '#e2e9ee',
      tableHeaderColor: dark ? '#1e3240' : '#f5f8fa',
      tableColor: dark ? '#192934' : '#fff',
    },
    Card: { borderRadius: '13px' },
  }
})
</script>

<template>
  <n-config-provider :theme="theme" :theme-overrides="overrides" :locale="zhCN" :date-locale="dateZhCN" :class="{ 'dark-mode': settingsStore.darkMode }">
    <n-message-provider>
      <router-view />
    </n-message-provider>
  </n-config-provider>
</template>
