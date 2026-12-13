<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { RouterLink } from 'vue-router'
import {
  NButton, NSpace, NIcon, NPopconfirm,
  NAlert, NModal, NInput, NUpload, useMessage
} from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import {
  AddOutline, RefreshOutline, TrashOutline, CreateOutline,
  QrCodeOutline, LinkOutline, RefreshCircleOutline,
  CloudDownloadOutline, CloudUploadOutline, ShareSocialOutline
} from '@vicons/ionicons5'
import { inboundApi, type Inbound, type CreateInboundParams } from '@/api/inbound'
import { systemApi } from '@/api/system'
import InboundModal from '@/components/InboundModal.vue'
import QRCodeModal from '@/components/QRCodeModal.vue'
import RuleList from '@/components/RuleList.vue'
import { generateInboundLink, generateSubscription } from '@/utils/link'
import { copyTextSmart } from '@/utils/clipboard'

const message = useMessage()
const loading = ref(false)
const submitting = ref(false)
const loadError = ref('')
const trafficUnavailable = ref(false)
let trafficBusy = false
let revision = 0
const inbounds = ref<Inbound[]>([])
const xrayDisabled = ref(false)

// 弹窗状态
const showInboundModal = ref(false)
const editingInbound = ref<Inbound | null>(null)

const showQRModal = ref(false)
const qrTitle = ref('')
const qrLink = ref('')

// 订阅弹窗
const showSubscriptionModal = ref(false)
const subscriptionLink = ref('')

let trafficTimer: number | null = null

function showQR(row: Inbound) {
  const link = generateInboundLink(row)
  if (!link) {
    message.warning('该协议不支持生成二维码')
    return
  }
  qrTitle.value = row.remark || `入站 ${row.port}`
  qrLink.value = link
  showQRModal.value = true
}

async function copyLink(row: Inbound) {
  const link = generateInboundLink(row)
  if (!link) {
    message.warning('该协议不支持生成链接')
    return
  }

  const result = await copyTextSmart(link)
  if (result.ok) {
    message.success('链接已复制')
    return
  }
  if (result.method === 'manual') {
    message.warning('自动复制失败，已弹出手动复制框')
  } else {
    message.error(`复制失败: ${result.reason || 'unknown'}`)
  }
}

// 订阅功能
function openSubscription() {
  const base64 = generateSubscription(inbounds.value)
  if (!base64 || base64 === btoa('')) {
    message.warning('没有可用的订阅链接')
    return
  }
  subscriptionLink.value = base64
  showSubscriptionModal.value = true
}

async function copySubscription() {
  const text = subscriptionLink.value || ''
  if (!text) return

  const result = await copyTextSmart(text)
  if (result.ok) {
    message.success('订阅内容已复制')
    return
  }
  if (result.method === 'manual') {
    message.warning('自动复制失败，已弹出手动复制框')
  } else {
    message.error(`复制失败: ${result.reason || 'unknown'}`)
  }
}

function showSubscriptionQR() {
  qrTitle.value = '订阅二维码'
  qrLink.value = subscriptionLink.value
  showQRModal.value = true
}

// 导出功能
function handleExport() {
  const data = inbounds.value.map(item => ({
    remark: item.remark,
    enable: item.enable,
    listen: item.listen,
    port: item.port,
    protocol: item.protocol,
    settings: item.settings,
    streamSettings: item.streamSettings,
    sniffing: item.sniffing,
    tag: item.tag,
    total: item.total,
    expiryTime: item.expiryTime,
    certificateId: item.certificateId
  }))
  
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `inbounds-${new Date().toISOString().slice(0,10)}.json`
  a.click()
  URL.revokeObjectURL(url)
  message.success('导出成功')
}

// 导入功能
async function handleImport(options: { file: UploadFileInfo }) {
  const file = options.file.file
  if (!file) return
  
  try {
    const text = await file.text()
    const data = JSON.parse(text) as CreateInboundParams[]
    
    if (!Array.isArray(data)) {
      message.error('无效的JSON格式')
      return
    }
    
    let successCount = 0
    let errorCount = 0
    
    for (const item of data) {
      try {
        await inboundApi.create(item)
        successCount++
      } catch {
        errorCount++
      }
    }
    
    message.success(`导入完成: 成功 ${successCount} 个, 失败 ${errorCount} 个`)
    fetchInbounds()
  } catch {
    message.error('解析JSON失败')
  }
}

async function fetchInbounds() {
  const version = ++revision
  loading.value = true
  loadError.value = ''
  try {
    const res = await inboundApi.list()
    if (version !== revision) return
    inbounds.value = res.data.data || []
    trafficUnavailable.value = false
  } catch (error: unknown) {
    if (version === revision) loadError.value = error instanceof Error ? error.message : '获取列表失败'
  } finally {
    if (version === revision) {
      loading.value = false
      syncTraffic()
    }
  }
}

async function syncTraffic() {
  if (document.hidden || xrayDisabled.value || loading.value || loadError.value || trafficBusy || !inbounds.value.length) return
  const version = revision
  trafficBusy = true
  try {
    const res = await systemApi.getTraffic()
    if (version !== revision) return
    trafficUnavailable.value = false
    const byTag = new Map((res.data.data || []).map(item => [item.tag, item]))
    inbounds.value = inbounds.value.map(i => {
      const s = byTag.get(i.tag)
      if (!s) return i
      return { ...i, up: s.uplink, down: s.downlink }
    })
  } catch {
    if (version === revision) trafficUnavailable.value = true
  } finally {
    trafficBusy = false
  }
}

function handleAdd() {
  editingInbound.value = null
  showInboundModal.value = true
}

function handleEdit(row: Inbound) {
  editingInbound.value = row
  showInboundModal.value = true
}

async function handleSubmit(data: CreateInboundParams) {
  if (submitting.value) return
  // 前置端口冲突校验
  const conflict = inbounds.value.find(i => i.port === data.port && (!editingInbound.value || i.id !== editingInbound.value.id))
  if (conflict) {
    message.error(`端口 ${data.port} 已被入站「${conflict.remark || conflict.id}」占用`)
    return
  }

  submitting.value = true
  try {
    if (editingInbound.value) {
      await inboundApi.update(editingInbound.value.id, data)
      message.success('更新成功')
    } else {
      await inboundApi.create(data)
      message.success('添加成功')
    }
    showInboundModal.value = false
    fetchInbounds()
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : '操作失败'
    message.error(msg)
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await inboundApi.delete(id)
    message.success('删除成功')
    fetchInbounds()
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : '删除失败'
    message.error(msg)
  }
}

async function handleResetTraffic(id: number) {
  try {
    await inboundApi.resetTraffic(id)
    message.success('流量已重置')
    fetchInbounds()
  } catch (error: unknown) {
    const msg = error instanceof Error ? error.message : '重置失败'
    message.error(msg)
  }
}

onMounted(() => {
  systemApi.getXrayStatus().then(({ data }) => { xrayDisabled.value = data.data.disabled }).catch(() => {})
  fetchInbounds()
  document.addEventListener('visibilitychange', syncTraffic)
  trafficTimer = window.setInterval(syncTraffic, 5000)
})

onUnmounted(() => {
  revision++
  document.removeEventListener('visibilitychange', syncTraffic)
  if (trafficTimer) clearInterval(trafficTimer)
})
</script>

<template>
  <div>
    <n-alert v-if="xrayDisabled" type="info" style="margin-bottom: 16px;">
      Xray 已停用，这里的入站配置当前处于离线状态。<router-link to="/quick-deploy">部署 sing-box 节点</router-link>
    </n-alert>
    <n-space justify="space-between" align="center" style="margin-bottom: 16px;">
      <h2 style="margin: 0;">入站规则</h2>
      <n-space>
        <n-button @click="openSubscription">
          <template #icon><n-icon :component="ShareSocialOutline" /></template>
          订阅链接
        </n-button>
        <n-button @click="handleExport">
          <template #icon><n-icon :component="CloudDownloadOutline" /></template>
          导出
        </n-button>
        <n-upload
          :show-file-list="false"
          accept=".json"
          :custom-request="({ file }) => handleImport({ file })"
        >
          <n-button>
            <template #icon><n-icon :component="CloudUploadOutline" /></template>
            导入
          </n-button>
        </n-upload>
        <n-button :loading="loading" @click="fetchInbounds">
          <template #icon><n-icon :component="RefreshOutline" /></template>
          刷新
        </n-button>
        <n-button type="primary" @click="handleAdd">
          <template #icon><n-icon :component="AddOutline" /></template>
          添加
        </n-button>
      </n-space>
    </n-space>

    <n-alert v-if="loadError" type="error" style="margin-bottom: 12px">
      {{ loadError }} {{ inbounds.length ? '当前显示上次加载的规则。' : '' }}
      <n-button text type="primary" @click="fetchInbounds">重试</n-button>
    </n-alert>
    <n-alert v-else-if="trafficUnavailable && !xrayDisabled" type="warning" style="margin-bottom: 12px">
      实时流量暂不可用，当前显示最近一次的记录。
    </n-alert>
    <RuleList v-if="!loadError || inbounds.length" :rows="inbounds" :loading="loading">
      <template #actions="{ row }">
        <n-button size="small" quaternary title="二维码" aria-label="二维码" @click="showQR(row)">
          <template #icon><n-icon :component="QrCodeOutline" /></template>
        </n-button>
        <n-button size="small" quaternary title="复制链接" aria-label="复制链接" @click="copyLink(row)">
          <template #icon><n-icon :component="LinkOutline" /></template>
        </n-button>
        <n-button size="small" quaternary title="编辑" aria-label="编辑入站" @click="handleEdit(row)">
          <template #icon><n-icon :component="CreateOutline" /></template>
        </n-button>
        <n-popconfirm positive-text="重置" negative-text="取消" @positive-click="handleResetTraffic(row.id)">
          <template #trigger>
            <n-button size="small" quaternary title="重置流量" aria-label="重置流量">
              <template #icon><n-icon :component="RefreshCircleOutline" /></template>
            </n-button>
          </template>
          确定重置「{{ row.remark || row.port }}」的流量记录？
        </n-popconfirm>
        <n-popconfirm positive-text="删除" negative-text="取消" @positive-click="handleDelete(row.id)">
          <template #trigger>
            <n-button size="small" quaternary type="error" title="删除" aria-label="删除入站">
              <template #icon><n-icon :component="TrashOutline" /></template>
            </n-button>
          </template>
          删除「{{ row.remark || row.port }}」也会删除关联的客户端。确定删除？
        </n-popconfirm>
      </template>
    </RuleList>

    <InboundModal
      :submitting="submitting"
      v-model:show="showInboundModal"
      :edit-data="editingInbound"
      @submit="handleSubmit"
    />

    <QRCodeModal
      v-model:show="showQRModal"
      :title="qrTitle"
      :link="qrLink"
    />

    <!-- 订阅弹窗 -->
    <n-modal
      v-model:show="showSubscriptionModal"
      preset="card"
      title="订阅链接"
      style="width: 600px; max-width: 90vw;"
    >
      <n-space vertical>
        <p style="color: var(--n-text-color-3); margin: 0;">
          订阅内容包含所有启用的入站规则链接（Base64编码）
        </p>
        <n-input
          :value="subscriptionLink"
          type="textarea"
          :autosize="{ minRows: 3, maxRows: 6 }"
          readonly
        />
        <n-space>
          <n-button type="primary" @click="copySubscription">复制内容</n-button>
          <n-button @click="showSubscriptionQR">显示二维码</n-button>
        </n-space>
      </n-space>
    </n-modal>
  </div>
</template>
