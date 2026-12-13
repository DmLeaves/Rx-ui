<script setup lang="ts">
import { ref, onBeforeUnmount, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NDrawer, NButton, NIcon, NPopconfirm } from 'naive-ui'
import { MenuOutline, LogOutOutline, SunnyOutline, MoonOutline, DesktopOutline } from '@vicons/ionicons5'
import SideNavigation from '@/components/SideNavigation.vue'
import { useAuthStore } from '@/stores/auth'
import { useSettingsStore } from '@/stores/settings'

const route = useRoute()
const authStore = useAuthStore()
const settings = useSettingsStore()
const host = location.host
const drawerOpen = ref(false)
const mobileQuery = window.matchMedia('(max-width: 860px)')
const mobile = ref(mobileQuery.matches)

function resize() {
  mobile.value = mobileQuery.matches
  drawerOpen.value = false
}

mobileQuery.addEventListener('change', resize)
onBeforeUnmount(() => mobileQuery.removeEventListener('change', resize))
watch(() => route.path, () => {
  drawerOpen.value = false
  window.scrollTo(0, 0)
})
</script>

<template>
  <div :class="['panel-shell', { compact: settings.collapsed }]">
    <aside v-if="!mobile">
      <side-navigation :compact="settings.collapsed" />
    </aside>
    <n-drawer v-else v-model:show="drawerOpen" placement="left" :width="242">
      <side-navigation @navigate="drawerOpen = false" />
    </n-drawer>
    <div class="panel-main">
      <header>
        <n-button quaternary circle :aria-expanded="mobile ? drawerOpen : !settings.collapsed"
          aria-label="切换导航" title="切换导航" @click="mobile ? drawerOpen = true : settings.toggleCollapsed()">
          <template #icon><n-icon :component="MenuOutline" /></template>
        </n-button>
        <div class="host" :title="host">
          <n-icon :component="DesktopOutline" :size="16" />
          <span>{{ host }}</span>
        </div>
        <n-button quaternary circle aria-label="切换深浅主题" :aria-pressed="settings.darkMode"
          :title="settings.darkMode ? '切换至浅色' : '切换至深色'" @click="settings.toggleDarkMode">
          <template #icon><n-icon :component="settings.darkMode ? SunnyOutline : MoonOutline" /></template>
        </n-button>
        <n-popconfirm positive-text="退出" negative-text="取消" @positive-click="authStore.logout">
          <template #trigger>
            <n-button quaternary aria-label="退出登录" title="退出登录">
              <template #icon><n-icon :component="LogOutOutline" /></template>
              <span v-if="!mobile">退出</span>
            </n-button>
          </template>
          确定退出登录？
        </n-popconfirm>
      </header>
      <main class="workspace-view">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style scoped>
.panel-shell { display: flex; align-items: flex-start; min-height: 100dvh; }
aside { flex: none; width: 218px; height: 100dvh; position: sticky; top: 0; }
.compact aside { width: 74px; }
.panel-main { flex: 1; min-width: 0; }
header {
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--line);
  padding: 0 24px;
  gap: 8px;
  height: 62px;
  background: var(--surface);
}
.host { display: flex; align-items: center; gap: 8px; color: var(--muted); margin-right: auto; min-width: 0; }
.host span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.workspace-view { max-width: 1550px; margin-inline: auto; padding: 24px 30px 50px; }
@media (max-width: 1050px) {
  aside { width: 182px; }
  .workspace-view { padding-inline: 18px; }
}
@media (max-width: 680px) {
  header { height: 54px; padding-inline: 10px; gap: 4px; }
  .workspace-view { padding: 16px 12px 34px; }
}
</style>
