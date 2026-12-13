<script setup lang="ts" generic="T extends Inbound | Client">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NEmpty, NIcon, NInput, NPagination, NSelect, NSkeleton, NTag } from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import type { Client, Inbound } from '@/api/inbound'
import { expiryMillis, formatBytes, formatExpiry } from '@/utils/format'

const props = defineProps<{ rows: T[]; loading: boolean; client?: boolean; inheritedExpiry?: number }>()
const query = ref('')
const filter = ref('all')
const sort = ref('default')
const page = ref(1)
const pageSize = 20
const root = ref<HTMLElement>()
const now = ref(Date.now())
let tick: number

const statuses = [
  { value: 'all', label: '全部状态' },
  { value: 'enabled', label: '启用' },
  { value: 'disabled', label: '禁用' },
  { value: 'expired', label: '已过期' },
  { value: 'spent', label: '流量耗尽' },
]
const order = [
  { value: 'default', label: '默认排序' },
  { value: 'traffic', label: '流量从高到低' },
  { value: 'expiry', label: '到期从早到晚' },
  { value: 'name', label: '按备注排序' },
]

function expiry(row: T) {
  return expiryMillis(row.expiryTime || props.inheritedExpiry || 0)
}

function state(row: T) {
  if (!row.enable) return 'disabled'
  if (expiry(row) && expiry(row) <= now.value) return 'expired'
  if (row.total > 0 && row.up + row.down >= row.total) return 'spent'
  return 'enabled'
}

function fields(row: T) {
  const metadata = 'port' in row ? [row.tag, row.protocol, row.listen, row.port] : []
  return [row.id, row.remark, ...metadata].join(' ').toLowerCase()
}

const matches = computed(() => {
  const words = query.value.trim().toLowerCase().split(/\s+/)
  const list = props.rows.filter(row => (filter.value === 'all' || state(row) === filter.value)
    && words.every(word => fields(row).includes(word)))
  switch (sort.value) {
    case 'expiry': return list.sort((a, b) => (expiry(a) || Infinity) - (expiry(b) || Infinity))
    case 'traffic': return list.sort((a, b) => (b.up + b.down) - (a.up + a.down))
    case 'name': return list.sort((a, b) => (a.remark || '').localeCompare(b.remark || '', 'zh-CN', { numeric: true }))
    default: return list
  }
})
const visible = computed(() => matches.value.slice((page.value - 1) * pageSize, page.value * pageSize))
function clear() {
  query.value = ''
  filter.value = 'all'
}
function turnPage(p: number) {
  page.value = p
  root.value?.scrollIntoView({ block: 'start' })
}
watch([query, filter, sort], () => page.value = 1)
watch(() => matches.value.length, length => {
  page.value = Math.min(page.value, Math.ceil(length / pageSize) || 1)
})
onMounted(() => { tick = window.setInterval(() => now.value = Date.now(), 30_000) })
onBeforeUnmount(() => window.clearInterval(tick))
</script>

<template>
  <section ref="root" class="rule-list" :aria-busy="loading">
    <div class="toolbar">
      <n-input v-model:value="query" :placeholder="client ? '搜索备注或 ID' : '搜索备注、端口、协议或标签'" clearable aria-label="搜索列表">
        <template #prefix><n-icon :component="SearchOutline" /></template>
      </n-input>
      <n-select v-model:value="filter" :options="statuses" aria-label="按状态筛选" />
      <n-select v-model:value="sort" :options="order" aria-label="列表排序" />
      <span role="status">{{ matches.length }} / {{ rows.length }} 项</span>
      <n-button v-if="query || filter !== 'all'" text type="primary" @click="clear">清除筛选</n-button>
    </div>

    <div v-if="loading && !rows.length" class="list-empty"><n-skeleton text :repeat="4" /></div>
    <n-empty v-else-if="!visible.length" class="list-empty"
      :description="rows.length ? '没有符合条件的记录' : client ? '此入站还没有客户端' : '还没有入站规则'" />
    <table v-else>
      <thead>
        <tr>
          <th scope="col">{{ client ? '客户端' : '入站规则' }}</th><th scope="col">状态</th>
          <th scope="col">已用流量</th><th scope="col">到期时间</th><th scope="col">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in visible" :key="row.id">
          <td class="name">
            <strong>{{ row.remark || ('port' in row ? row.tag : '') || '未命名' }}</strong>
            <span class="minor">#{{ row.id }}</span>
            <div v-if="'port' in row" class="meta"><b>{{ row.protocol }}</b>{{ row.listen || '*' }}:{{ row.port }}</div>
            <div v-else class="meta">{{ row.uuid ? 'UUID' : row.password ? '密码' : '凭据' }} · {{ row.uuid || row.password ? '••••••••' : '未设置' }}</div>
          </td>
          <td class="status">
            <n-tag size="small" :bordered="false" :type="state(row) === 'enabled' ? 'success' : state(row) === 'disabled' ? 'default' : 'warning'">
              {{ statuses.find(s => s.value === state(row))?.label }}
            </n-tag>
          </td>
          <td class="traffic">
            <div>{{ formatBytes(row.up + row.down) }} <span v-if="row.total" class="minor">/ {{ formatBytes(row.total) }}</span></div>
            <progress v-if="row.total > 0" :value="row.up + row.down" :max="row.total" aria-label="已用流量" />
            <div class="minor">↑ {{ formatBytes(row.up) }} &nbsp; ↓ {{ formatBytes(row.down) }}</div>
          </td>
          <td class="expiry" :title="expiry(row) ? new Date(expiry(row)).toLocaleString('zh-CN') : undefined">
            {{ formatExpiry(expiry(row)) }}
            <div v-if="client && !row.expiryTime" class="minor">跟随入站</div>
          </td>
          <td class="commands"><div class="actions"><slot name="actions" :row="row" /></div></td>
        </tr>
      </tbody>
    </table>
    <div v-if="matches.length > pageSize" class="pagination">
      <n-pagination :page="page" :page-size="pageSize" :item-count="matches.length" :page-slot="5" size="small" @update:page="turnPage" />
    </div>
  </section>
</template>

<style scoped>
.rule-list {
  scroll-margin-top: 12px;
  background: var(--surface);
  border-radius: 14px;
  border: 1px solid var(--line);
  box-shadow: var(--shadow);
  font-variant-numeric: tabular-nums;
}
.toolbar, .actions, .pagination { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
.toolbar { padding: 15px 16px; }
.toolbar .n-input { max-width: 365px; min-width: 196px; flex: 1 1 195px; }
.toolbar .n-select { width: 145px; }
.toolbar > span { margin-left: auto; color: var(--muted); font-size: 13px; }
.pagination { justify-content: flex-end; border-top: 1px solid var(--line); padding: 12px 16px; }
.list-empty { padding: 45px 18px; }
table { width: 100%; text-align: left; border-collapse: collapse; font-size: 13px; }
th, td { padding: 14px 12px; border-top: 1px solid var(--line); overflow-wrap: anywhere; }
th:first-child, td:first-child { padding-left: 18px; }
th { background: var(--soft); font-weight: 550; color: var(--muted); padding-block: 10px; }
tbody tr:hover { background: var(--soft); }
.name { width: 28%; max-width: 250px; }
.name strong { font-size: 14px; }
.name strong + span { margin-left: 7px; }
.meta, .minor { font-size: 12px; color: var(--muted); }
.meta { margin-top: 5px; }
.meta b { font-weight: 550; color: var(--blue); margin-right: 8px; }
.traffic { width: 24%; }
.traffic progress { width: min(100%, 160px); accent-color: var(--accent); display: block; height: 6px; margin: 5px 0; }
.actions { gap: 4px; }
.expiry, .status { white-space: nowrap; }
.commands { width: 234px; }
.actions :deep(.n-button) { width: 34px; }
@media (max-width: 1030px) {
  th, td { padding-inline: 8px; }
  .name { width: 22%; }
}
@media (max-width: 760px) {
  .toolbar { padding: 12px; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .toolbar .n-input { min-width: 0; max-width: none; grid-column: 1 / -1; }
  .toolbar .n-select { width: 100%; }
  .toolbar > span { margin-left: 0; }
  .toolbar .n-button { justify-self: end; }
  table, tbody { display: block; }
  thead { position: absolute; clip-path: inset(100%); height: 1px; width: 1px; overflow: hidden; }
  tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; padding: 14px; gap: 10px; border-top: 1px solid var(--line); }
  td, td:first-child { border: 0; padding: 0; }
  .name, .commands, .traffic { width: auto; max-width: none; }
  .commands { grid-column: 1 / -1; }
  .actions { gap: 12px; }
  .actions :deep(.n-button) { width: 38px; height: 36px; }
  .expiry, .status { text-align: right; }
  .expiry::before { content: '到期 '; color: var(--muted); }
  .pagination { justify-content: center; padding: 10px 0; }
}
</style>
