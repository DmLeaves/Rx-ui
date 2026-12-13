<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { NIcon } from 'naive-ui'
import {
  GridOutline, ServerOutline, PeopleOutline, ShieldCheckmarkOutline, SettingsOutline,
  PersonCircleOutline, GitNetworkOutline, RocketOutline,
} from '@vicons/ionicons5'

defineProps<{ compact?: boolean }>()
defineEmits<{ navigate: [] }>()
const sections = [
  { title: '工作区', links: [
    { label: '仪表盘', to: '/', icon: GridOutline },
    { label: '入站规则', to: '/inbounds', icon: ServerOutline },
    { label: '快速部署', to: '/quick-deploy', icon: RocketOutline },
    { label: '客户端', to: '/clients', icon: PeopleOutline },
    { label: '链式代理', to: '/chained-proxy', icon: GitNetworkOutline },
  ] },
  { title: '系统管理', links: [
    { label: '证书管理', to: '/certificates', icon: ShieldCheckmarkOutline },
    { label: '用户管理', to: '/users', icon: PersonCircleOutline },
    { label: '系统设置', to: '/settings', icon: SettingsOutline },
  ] },
]
</script>

<template>
  <nav :class="['navigation', { compact }]" aria-label="主导航">
    <router-link class="brand" to="/" aria-label="Rx-ui 仪表盘" @click="$emit('navigate')">
      <img src="/rx.svg" alt="" width="36" height="36">
      <span v-if="!compact">Rx-ui</span>
    </router-link>
    <div v-for="section in sections" :key="section.title" class="nav-section">
      <div v-if="!compact" class="label">{{ section.title }}</div>
      <router-link v-for="link in section.links" :key="link.to" :to="link.to"
        class="nav-item" :title="compact ? link.label : undefined" :aria-label="link.label"
        @click="$emit('navigate')">
        <n-icon :component="link.icon" :size="19" />
        <span v-if="!compact">{{ link.label }}</span>
      </router-link>
    </div>
  </nav>
</template>

<style scoped>
.navigation {
  height: 100%;
  overflow-y: auto;
  background: #102638;
  color: #d2e0e8;
  padding: 0 14px 24px;
  font: 14px/1.5 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', system-ui, sans-serif;
}
.brand, .nav-item { display: flex; align-items: center; gap: 12px; }
.brand { height: 78px; padding-inline: 10px; color: #fff; font-size: 23px; font-weight: 700; letter-spacing: -.7px; }
.nav-section { display: grid; gap: 4px; margin-top: 15px; }
.nav-section + .nav-section { padding-top: 22px; margin-top: 22px; border-top: 1px solid #2a4353; }
.label { color: #92aab9; font-size: 12px; margin: 0 0 6px 14px; }
.nav-item { padding-inline: 14px; height: 43px; border-radius: 9px; transition: background-color .16s; }
.nav-item:hover { background: #1a364a; color: #fff; }
.nav-item.router-link-exact-active { background: #214b50; color: #85f0d5; font-weight: 600; }
.compact .brand, .compact .nav-item { padding-inline: 0; justify-content: center; }
</style>
