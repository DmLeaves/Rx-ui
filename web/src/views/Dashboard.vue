<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NAlert, NButton, NIcon, NInput, NPopconfirm, NSelect, NSkeleton, useMessage } from 'naive-ui'
import {
  ArrowDownOutline, ArrowForwardOutline, ArrowUpOutline, BarChartOutline, HardwareChipOutline,
  RefreshOutline, SearchOutline, SwapVerticalOutline,
} from '@vicons/ionicons5'
import { systemApi, type SystemStatus, type XrayEvent } from '@/api/system'
import { formatBytes, formatDuration } from '@/utils/format'

const message = useMessage()
const status = ref<SystemStatus>()
const events = ref<XrayEvent[]>([])
const statusError = ref(false)
const eventsError = ref(false)
const updated = ref('')
const refreshing = ref(false)
const interval = ref(10)
const filter = ref('')
const level = ref('all')
const intervalOptions = [
  { label: '每 10 秒', value: 10 }, { label: '每 30 秒', value: 30 },
  { label: '每 60 秒', value: 60 }, { label: '手动刷新', value: 0 },
]
const levelOptions = [
  { label: '全部级别', value: 'all' }, { label: '错误', value: 'ERROR' },
  { label: '警告', value: 'WARN' }, { label: '信息', value: 'INFO' },
]
const visibleEvents = computed(() => {
  const query = filter.value.trim().toLowerCase()
  return events.value.filter(event => (level.value === 'all' || level.value === event.level)
    && [event.type, event.time, event.message].join(' ').toLowerCase().includes(query))
})
const memoryPercent = computed(() => {
  const memory = status.value?.memory
  return memory?.total ? memory.used / memory.total * 100 : null
})
const trafficTotal = computed(() => status.value ? status.value.traffic.up + status.value.traffic.down : 0)
const actions = {
  start: { run: systemApi.startXray, text: '启动' },
  stop: { run: systemApi.stopXray, text: '停止' },
  restart: { run: systemApi.restartXray, text: '重启' },
}
const busy = ref<keyof typeof actions>()
let timer: number | undefined
let disposed = false

function schedule() {
  window.clearTimeout(timer)
  if (!disposed && !document.hidden && interval.value && !refreshing.value && !busy.value) {
    timer = window.setTimeout(refresh, interval.value * 1000)
  }
}

async function readStatus() {
  try {
    const { data } = await systemApi.getStatus()
    if (!data.data) throw new Error()
    status.value = data.data
    updated.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    statusError.value = false
  } catch {
    statusError.value = true
  }
}

async function readEvents() {
  try {
    const { data } = await systemApi.getXrayEvents(80)
    events.value = (data.data || []).slice().reverse()
    eventsError.value = false
  } catch {
    eventsError.value = true
  }
}

async function refresh() {
  if (refreshing.value || busy.value || disposed) return
  window.clearTimeout(timer)
  refreshing.value = true
  await Promise.all([readStatus(), readEvents()])
  refreshing.value = false
  schedule()
}

async function control(action: keyof typeof actions) {
  if (busy.value || refreshing.value || statusError.value || status.value?.xray.disabled) return
  window.clearTimeout(timer)
  busy.value = action
  try {
    await actions[action].run()
    message.success(`Xray 已${actions[action].text}`)
  } catch (error) {
    message.error(error instanceof Error ? error.message : `${actions[action].text}失败`)
  } finally {
    busy.value = undefined
    await refresh()
  }
}

function onVisibilityChange() {
  if (document.hidden) window.clearTimeout(timer)
  else if (interval.value) refresh()
}

watch(interval, schedule)
onMounted(() => {
  refresh()
  document.addEventListener('visibilitychange', onVisibilityChange)
})
onBeforeUnmount(() => {
  disposed = true
  window.clearTimeout(timer)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <div class="dashboard">
    <div class="heading">
      <div class="header-title">
        <h2>仪表盘</h2>
        <span v-if="updated" class="detail">更新于 {{ updated }}</span>
      </div>
      <div class="tools">
        <n-select v-model:value="interval" aria-label="自动刷新间隔" :options="intervalOptions" />
        <n-button :loading="refreshing" :disabled="!!busy" @click="refresh">
          <template #icon><n-icon :component="RefreshOutline" /></template>刷新
        </n-button>
      </div>
    </div>
    <n-alert v-if="statusError" type="error">
      暂时无法获取系统状态。{{ status ? '当前显示上次的数据，服务操作已暂停。' : '请检查连接后重试。' }}
      <n-button text type="primary" :disabled="refreshing" @click="refresh">重试</n-button>
    </n-alert>
    <div v-if="!status && !statusError" class="metrics" aria-label="正在加载系统状态">
      <n-skeleton v-for="index in 3" :key="index" height="156px" :sharp="false" />
    </div>
    <template v-if="status">
      <div class="metrics">
        <section class="surface metric">
          <h3><n-icon :component="HardwareChipOutline" />CPU 使用率<span>{{ status.cpu.cores }} 核</span></h3>
          <strong>{{ status.cpu.percent.toFixed(1) }}<small>%</small></strong>
          <progress aria-label="CPU 使用率" :value="status.cpu.percent" max="100" />
          <span class="detail" title="最近 1、5、15 分钟的平均负载">
            平均负载 {{ status.load.map(load => load.toFixed(2)).join(' / ') }}
          </span>
        </section>
        <section class="surface metric blue">
          <h3><n-icon :component="BarChartOutline" />内存使用率</h3>
          <strong v-if="memoryPercent !== null">{{ memoryPercent.toFixed(1) }}<small>%</small></strong>
          <strong v-else>—</strong>
          <progress aria-label="内存使用率" :value="memoryPercent ?? 0" max="100" />
          <span class="detail">{{ memoryPercent === null ? '内存信息暂不可用' : `已用 ${formatBytes(status.memory.used)} / ${formatBytes(status.memory.total)}` }}</span>
        </section>
        <section class="surface metric">
          <h3><n-icon :component="SwapVerticalOutline" />入站总流量</h3>
          <strong>{{ formatBytes(trafficTotal) }}</strong>
          <progress :class="{ traffic: trafficTotal > 0 }" aria-label="上传流量占比" :value="status.traffic.up" :max="trafficTotal || 1" />
          <div class="directions detail">
            <span><n-icon :component="ArrowUpOutline" />上传 {{ formatBytes(status.traffic.up) }}</span>
            <span><n-icon :component="ArrowDownOutline" />下载 {{ formatBytes(status.traffic.down) }}</span>
          </div>
        </section>
      </div>

      <div class="overview">
        <section class="surface">
          <h3>服务状态</h3>
          <div class="service">
            <b>sing-box</b>
            <span :class="['badge', status.singBox.running ? 'running' : '']">
              {{ status.singBox.running ? '运行中' : '已停止' }}
            </span>
            <router-link to="/quick-deploy" class="link">管理节点<n-icon :component="ArrowForwardOutline" /></router-link>
          </div>
          <div class="service">
            <b>Xray</b>
            <span :class="['badge', { running: status.xray.running && !status.xray.disabled, stopped: !status.xray.running && !status.xray.disabled }]">
              {{ status.xray.disabled ? '已禁用' : status.xray.running ? '运行中' : '已停止' }}
            </span>
            <div v-if="!status.xray.disabled" class="controls">
              <n-button v-if="!status.xray.running" size="small" type="primary" :loading="busy === 'start'"
                :disabled="!!busy || refreshing || statusError" @click="control('start')">启动</n-button>
              <n-popconfirm v-else positive-text="停止" negative-text="取消" @positive-click="control('stop')">
                <template #trigger>
                  <n-button size="small" :loading="busy === 'stop'" :disabled="!!busy || refreshing || statusError">停止</n-button>
                </template>
                停止后，使用 Xray 的连接将中断。确定停止？
              </n-popconfirm>
              <n-popconfirm positive-text="重启" negative-text="取消" @positive-click="control('restart')">
                <template #trigger>
                  <n-button size="small" :loading="busy === 'restart'" :disabled="!!busy || refreshing || statusError">重启</n-button>
                </template>
                重启将短暂中断 Xray 连接。确定重启？
              </n-popconfirm>
            </div>
            <div v-if="!status.xray.disabled" class="service-detail detail">
              {{ status.xray.version }} · 守护目标为{{ status.xray.desired === false ? '手动停止' : '保持运行' }}
            </div>
          </div>
        </section>
        <section class="surface">
          <h3>运行概况</h3>
          <dl>
            <dt>系统已运行</dt><dd>{{ formatDuration(status.uptime) }}</dd>
            <dt>面板已运行</dt><dd>{{ formatDuration(status.panelUptime) }}</dd>
            <dt>入站规则</dt>
            <dd><router-link class="link" to="/inbounds">{{ status.inboundCount }} 条<n-icon :component="ArrowForwardOutline" /></router-link></dd>
          </dl>
        </section>
      </div>
    </template>

    <section class="surface events">
      <div class="heading">
        <h3>Xray 守护事件<span>{{ visibleEvents.length }} / {{ events.length }}</span></h3>
        <div class="tools">
          <n-input v-model:value="filter" placeholder="搜索事件或消息" clearable aria-label="搜索事件或消息">
            <template #prefix><n-icon :component="SearchOutline" /></template>
          </n-input>
          <n-select v-model:value="level" :options="levelOptions" aria-label="日志级别" />
        </div>
      </div>
      <n-alert v-if="eventsError" type="warning">事件日志更新失败。{{ events.length ? '当前显示上次记录。' : '' }}
        <n-button text type="primary" :disabled="refreshing" @click="refresh">重试</n-button>
      </n-alert>
      <ol v-if="visibleEvents.length" aria-label="最近的事件，按时间倒序排列">
        <li v-for="(event, idx) in visibleEvents" :key="idx">
          <time>{{ event.time }}</time>
          <span class="level" :data-level="event.level">{{ event.level }}</span>
          <code>{{ event.type }}</code>
          <span>{{ event.message }}</span>
        </li>
      </ol>
      <div v-else-if="!eventsError" class="no-events">
        <template v-if="filter || level !== 'all'">
          没有匹配的事件 <n-button text type="primary" @click="filter = ''; level = 'all'">清除筛选</n-button>
        </template>
        <template v-else>{{ refreshing ? '正在读取事件…' : '暂无守护事件' }}</template>
      </div>
    </section>
  </div>
</template>

<style scoped>
.dashboard { display: grid; gap: 18px; font-variant-numeric: tabular-nums; }
.heading, .header-title, .tools, h3, .service, .directions, .controls, .link, .directions span {
  display: flex; align-items: center; gap: 8px;
}
.heading { justify-content: space-between; flex-wrap: wrap; gap: 12px; }
.header-title { gap: 14px; }
.tools { max-width: 100%; }
.tools .n-select { width: 114px; flex: none; }
.tools .n-input { min-width: 0; width: 210px; }
.detail, h3 > span { color: var(--muted); font-size: 13px; font-weight: 400; }
.metrics, .overview { display: grid; gap: 16px; grid-template-columns: repeat(3, minmax(0, 1fr)); }
.overview { grid-template-columns: minmax(0, 1.65fr) minmax(0, 1fr); }
.surface {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 18px 21px;
  box-shadow: var(--shadow);
  min-width: 0;
}
h3 { font-size: 16px; font-weight: 650; }
.metric h3 { font-size: 14px; font-weight: 550; }
.metric h3 > span { margin-left: auto; }
.metric .n-icon { font-size: 18px; color: var(--accent); }
.metric.blue .n-icon, .directions span:last-child .n-icon { color: var(--blue); }
.metric strong { display: block; font-size: 30px; line-height: 1.2; margin-block: 14px; font-weight: 640; }
.metric small { font-size: 20px; margin-left: 4px; }
progress { display: block; width: 100%; height: 6px; margin-bottom: 10px; appearance: none; border: none; border-radius: 6px; overflow: hidden; background: var(--track, var(--line)); }
progress::-webkit-progress-bar { background: var(--track, var(--line)); }
progress::-webkit-progress-value { background: var(--fill, var(--accent)); }
progress::-moz-progress-bar { background: var(--fill, var(--accent)); }
.blue progress { --fill: var(--blue); }
.traffic { --track: var(--blue); }
.directions { flex-wrap: wrap; gap: 4px 12px; }
.directions span { gap: 3px; }
.directions .n-icon { font-size: 14px; }
.service { flex-wrap: wrap; gap: 6px 14px; padding-top: 16px; }
.service + .service { margin-top: 14px; border-top: 1px solid var(--line); }
.service b { min-width: 66px; font-weight: 600; }
.service-detail { width: 100%; overflow-wrap: anywhere; }
.badge, .level { display: inline-flex; justify-content: center; align-items: center; gap: 6px; padding: 3px 9px; border-radius: 6px; font-size: 12px; background: var(--soft); color: var(--muted); }
.badge::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
.running { color: var(--accent); background: var(--accent-soft); }
.stopped, [data-level=WARN] { color: var(--warn); background: var(--warn-soft); }
[data-level=ERROR] { color: var(--error); background: var(--error-soft); }
[data-level=INFO] { color: var(--blue); background: var(--blue-soft); }
.service .link, .controls { margin-left: auto; }
.link { color: var(--accent); font-weight: 550; font-size: 13px; gap: 4px; }
.link:hover { text-decoration: underline; }
dl { display: grid; grid-template-columns: 1fr auto; align-items: center; gap: 17px; margin: 18px 0 0; }
dt, time, code { color: var(--muted); }
dd { margin: 0; justify-self: end; font-weight: 550; }
.events { padding-bottom: 0; }
.events .heading { margin-bottom: 14px; }
.events .n-alert { margin-bottom: 14px; }
ol { margin: 0; padding: 0; max-height: 315px; overflow-y: auto; }
li {
  display: grid;
  grid-template-columns: 158px 58px minmax(105px, 16%) 1fr;
  gap: 14px;
  align-items: baseline;
  border-top: 1px solid var(--line);
  padding: 11px 0;
  overflow-wrap: anywhere;
  font-size: 13px;
}
li > span:last-child { white-space: pre-wrap; }
time, code { font-size: 12px; font-family: Consolas, monospace; }
.no-events { text-align: center; color: var(--muted); padding: 26px 0 38px; }
@media (max-width: 1140px) {
  .surface { padding: 15px; }
  .metrics, .overview, .dashboard { gap: 12px; }
  .metric .detail { font-size: 12px; }
  .metric strong { font-size: 25px; }
  .events { padding-bottom: 0; }
}
@media (max-width: 760px) {
  .metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .metric:last-child { grid-column: 1 / -1; }
  .overview { grid-template-columns: minmax(0, 1fr); }
  li { grid-template-columns: auto 1fr; align-items: center; gap: 6px 10px; }
  li time { grid-column: 1 / -1; }
  li > span:last-child { grid-column: 1 / -1; }
  .events .tools { width: 100%; }
  .events .tools .n-input { width: 100%; }
}
@media (max-width: 520px) {
  .dashboard > .heading { gap: 7px; }
  .header-title { flex-direction: column; align-items: start; gap: 0; }
  .header-title .detail { font-size: 11px; }
  .tools .n-select { width: 104px; }
  .metrics { gap: 8px; }
  .metric { padding: 12px; }
  .metric h3 { font-size: 13px; gap: 5px; flex-wrap: wrap; }
  .metric strong { margin-block: 8px; }
  .metric h3 > span { font-size: 11px; }
  .metric .detail { font-size: 11px; }
  .metric:last-child { display: grid; grid-template-columns: auto 1fr; align-items: center; gap: 8px; }
  .metric:last-child strong { justify-self: end; font-size: 20px; margin: 0; }
  .metric:last-child progress, .directions { grid-column: 1 / -1; margin-bottom: 0; }
}
</style>
