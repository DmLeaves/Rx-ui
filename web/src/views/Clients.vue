<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { NAlert, NButton, NSpace, NIcon, NPopconfirm, NDatePicker, NSelect, NModal, NForm, NFormItem, NInput, NInputNumber, NSwitch, useMessage } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { AddOutline, RefreshOutline, TrashOutline, CreateOutline, QrCodeOutline } from '@vicons/ionicons5'
import { inboundApi, type Inbound, type Client, type CreateClientParams } from '@/api/inbound'
import RuleList from '@/components/RuleList.vue'
import { generateClientLink } from '@/utils/link'
import { generateRandomString, expiryMillis } from '@/utils/format'
import QRCodeModal from '@/components/QRCodeModal.vue'
import { v4 as uuidv4 } from 'uuid'

const message = useMessage()
const loading = ref(false)
const loadingInbounds = ref(false)
const loadError = ref('')
let queryVersion = 0
const submitting = ref(false)

// 入站规则列表
const inbounds = ref<Inbound[]>([])
const inboundOptions = ref<SelectOption[]>([])
const selectedInboundId = ref<number | null>(null)

// 客户端列表
const clients = ref<Client[]>([])

// 弹窗
const showClientModal = ref(false)
const editingClient = ref<Client | null>(null)
const clientForm = ref<CreateClientParams>({
  remark: '',
  uuid: '',
  password: '',
  flow: '',
  enable: true,
  total: 0,
  expiryTime: 0
})

const showQRModal = ref(false)
const qrTitle = ref('')
const qrLink = ref('')

async function fetchInbounds() {
  if (loadingInbounds.value) return
  loadingInbounds.value = true
  loadError.value = ''
  try {
    const res = await inboundApi.list()
    inbounds.value = res.data.data || []
    inboundOptions.value = inbounds.value.map(i => ({
      label: `${i.remark || i.tag || '入站'} (${i.protocol}:${i.port})`,
      value: i.id
    }))
    if (!getCurrentInbound()) selectedInboundId.value = inbounds.value[0]?.id ?? null
    else await fetchClients()
  } catch (error: unknown) {
    loadError.value = error instanceof Error ? error.message : '获取入站列表失败'
  } finally {
    loadingInbounds.value = false
  }
}

async function fetchClients() {
  const version = ++queryVersion
  const id = selectedInboundId.value
  loadError.value = ''
  loading.value = !!id
  if (!id) return
  try {
    const res = await inboundApi.listClients(id)
    if (version === queryVersion) clients.value = res.data.data || []
  } catch (error: unknown) {
    if (version === queryVersion) loadError.value = error instanceof Error ? error.message : '获取客户端列表失败'
  } finally {
    if (version === queryVersion) loading.value = false
  }
}

function getCurrentInbound(): Inbound | undefined {
  return inbounds.value.find(i => i.id === selectedInboundId.value)
}

function handleAdd() {
  editingClient.value = null
  const inbound = getCurrentInbound()
  clientForm.value = {
    remark: '',
    uuid: ['vmess', 'vless'].includes(inbound?.protocol || '') ? uuidv4() : '',
    password: '',
    flow: '',
    enable: true,
    total: 0,
    expiryTime: 0
  }
  showClientModal.value = true
}

function handleEdit(row: Client) {
  editingClient.value = row
  clientForm.value = {
    remark: row.remark || '',
    uuid: row.uuid,
    password: row.password,
    flow: row.flow,
    enable: row.enable,
    total: row.total,
    expiryTime: row.expiryTime
  }
  showClientModal.value = true
}

async function handleSubmit() {
  if (!selectedInboundId.value) return
  if (submitting.value) return
  const protocol = getCurrentInbound()?.protocol || ''
  if (['vmess', 'vless'].includes(protocol) && !clientForm.value.uuid?.trim()) {
    message.warning('请输入或生成 UUID')
    return
  }
  if (['trojan', 'shadowsocks'].includes(protocol) && !clientForm.value.password?.trim()) {
    message.warning('请输入或生成密码')
    return
  }

  submitting.value = true
  try {
    if (editingClient.value) {
      await inboundApi.updateClient(selectedInboundId.value, editingClient.value.id, clientForm.value)
      message.success('更新成功')
    } else {
      await inboundApi.addClient(selectedInboundId.value, clientForm.value)
      message.success('添加成功')
    }
    showClientModal.value = false
    fetchClients()
  } catch (error: any) {
    message.error(error.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(clientId: number) {
  if (!selectedInboundId.value) return
  try {
    await inboundApi.deleteClient(selectedInboundId.value, clientId)
    message.success('删除成功')
    fetchClients()
  } catch (error: any) {
    message.error(error.message || '删除失败')
  }
}

function handleShowQR(row: Client) {
  const inbound = getCurrentInbound()
  if (!inbound) return

  const link = generateClientLink(row, inbound)
  
  if (!link) {
    message.warning('该协议不支持生成二维码')
    return
  }

  qrTitle.value = row.remark || 'client'
  qrLink.value = link
  showQRModal.value = true
}

function generateUUID() {
  clientForm.value.uuid = uuidv4()
}

function generatePassword() {
  clientForm.value.password = generateRandomString()
}

watch(selectedInboundId, () => {
  clients.value = []
  fetchClients()
})

onMounted(() => {
  fetchInbounds()
})
</script>

<template>
  <div>
    <n-space justify="space-between" align="center" style="margin-bottom: 16px;">
      <h2 style="margin: 0;">客户端管理</h2>
      <n-space>
        <n-select
          v-model:value="selectedInboundId"
          :options="inboundOptions"
          placeholder="选择入站规则"
          style="width: min(280px, calc(100vw - 30px));"
          filterable
          aria-label="选择入站规则"
          :disabled="loadingInbounds || submitting"
        />
        <n-button :loading="loadingInbounds || loading" @click="fetchInbounds">
          <template #icon><n-icon :component="RefreshOutline" /></template>
          刷新
        </n-button>
        <n-button type="primary" :disabled="!selectedInboundId" @click="handleAdd">
          <template #icon><n-icon :component="AddOutline" /></template>
          添加客户端
        </n-button>
      </n-space>
    </n-space>

    <n-alert v-if="loadError" type="error">
      {{ loadError }} <n-button text type="primary" @click="fetchInbounds">重试</n-button>
    </n-alert>
    <n-alert v-else-if="!loadingInbounds && !selectedInboundId" type="info">
      请先在 <router-link to="/inbounds">入站规则</router-link> 中添加入站。
    </n-alert>
    <RuleList v-else :key="selectedInboundId || 0" :rows="clients" :loading="loading || loadingInbounds"
      client :inherited-expiry="getCurrentInbound()?.expiryTime">
      <template #actions="{ row }">
        <n-button size="small" quaternary title="二维码" aria-label="二维码" @click="handleShowQR(row)">
          <template #icon><n-icon :component="QrCodeOutline" /></template>
        </n-button>
        <n-button size="small" quaternary title="编辑" aria-label="编辑客户端" @click="handleEdit(row)">
          <template #icon><n-icon :component="CreateOutline" /></template>
        </n-button>
        <n-popconfirm positive-text="删除" negative-text="取消" @positive-click="handleDelete(row.id)">
          <template #trigger>
            <n-button size="small" quaternary type="error" title="删除" aria-label="删除客户端">
              <template #icon><n-icon :component="TrashOutline" /></template>
            </n-button>
          </template>
          确定删除「{{ row.remark || row.id }}」？
        </n-popconfirm>
      </template>
    </RuleList>

    <!-- 客户端编辑弹窗 -->
    <n-modal
      v-model:show="showClientModal"
      :title="editingClient ? '编辑客户端' : '添加客户端'"
      preset="card"
      style="width: 500px;"
      :closable="!submitting"
      :close-on-esc="!submitting"
      :mask-closable="false"
    >
      <n-form label-placement="left" label-width="100">
        <n-form-item label="备注">
          <n-input v-model:value="clientForm.remark" placeholder="可选，用于标识客户端" />
        </n-form-item>

        <n-form-item v-if="['vmess', 'vless'].includes(getCurrentInbound()?.protocol || '')" label="UUID">
          <n-space>
            <n-input v-model:value="clientForm.uuid" style="width: min(280px, 100%);" />
            <n-button @click="generateUUID">生成</n-button>
          </n-space>
        </n-form-item>

        <n-form-item v-if="getCurrentInbound()?.protocol === 'vless'" label="Flow">
          <n-select
            v-model:value="clientForm.flow"
            :options="[{ label: '无', value: '' }, { label: 'xtls-rprx-vision', value: 'xtls-rprx-vision' }]"
          />
        </n-form-item>

        <n-form-item v-if="['trojan', 'shadowsocks'].includes(getCurrentInbound()?.protocol || '')" label="密码">
          <n-space>
            <n-input v-model:value="clientForm.password" type="password" show-password-on="click" style="width: min(280px, 100%);" />
            <n-button @click="generatePassword">生成</n-button>
          </n-space>
        </n-form-item>

        <n-form-item label="启用">
          <n-switch v-model:value="clientForm.enable" />
        </n-form-item>

        <n-form-item label="到期时间">
          <n-date-picker type="datetime" clearable placeholder="跟随入站规则" style="width: 100%"
            :value="clientForm.expiryTime ? expiryMillis(clientForm.expiryTime) : null"
            @update:value="v => clientForm.expiryTime = v || 0" />
        </n-form-item>
        <n-form-item label="流量限制 (GB)">
          <n-input-number
            :value="clientForm.total ? clientForm.total / (1024 * 1024 * 1024) : 0"
            @update:value="(v: number | null) => clientForm.total = Math.round((v || 0) * 1024 * 1024 * 1024)"
            :min="0"
            :precision="2"
            placeholder="0 表示不限制"
            style="width: 100%;"
          />
        </n-form-item>
      </n-form>

      <template #footer>
        <n-space justify="end">
          <n-button :disabled="submitting" @click="showClientModal = false">取消</n-button>
          <n-button type="primary" :loading="submitting" :disabled="submitting" @click="handleSubmit">{{ editingClient ? '保存' : '添加' }}</n-button>
        </n-space>
      </template>
    </n-modal>

    <QRCodeModal
      v-model:show="showQRModal"
      :title="qrTitle"
      :link="qrLink"
    />
  </div>
</template>
