<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { NAlert, NButton, NCard, NEmpty, NForm, NFormItem, NInput, NInputNumber, NModal, NPopconfirm, NSelect, NSpace, NTable, NTag, useMessage } from 'naive-ui'
import { certificateApi, type Certificate } from '@/api/certificate'
import { singBoxApi, type SingBoxNode, type SingBoxProtocol, type SingBoxTLSMode } from '@/api/singbox'
import QRCodeModal from '@/components/QRCodeModal.vue'
import { copyTextSmart } from '@/utils/clipboard'

const protocols = [
  { label: 'VLESS + REALITY · TCP', value: 'vless' },
  { label: 'Hysteria2 · UDP', value: 'hysteria2' },
  { label: 'TUIC · UDP', value: 'tuic' },
  { label: 'AnyTLS · TCP', value: 'anytls' }
]
const certificateSources = [
  { label: '自动生成自签证书', value: 'self-signed' },
  { label: 'ACME 自动签发', value: 'acme' },
  { label: '使用已有证书', value: 'existing' }
]
const message = useMessage()
const nodes = ref<SingBoxNode[]>([])
const certificates = ref<Certificate[]>([])
const running = ref(false)
const loading = ref(true)
const busy = ref(false)
const deleting = ref<number>()
const errorMessage = ref('')
const protocol = ref<SingBoxProtocol>('hysteria2')
const tlsMode = ref<SingBoxTLSMode>('self-signed')
const realityServerName = ref('')
const realitySNI = ref('')
const certificateId = ref<number | null>(null)
const acmeEmail = ref('')
const name = ref('')
const host = ref('')
const serverName = ref('')
const port = ref<number | null>(null)
const showQR = ref(false)
const qrNode = ref<SingBoxNode>()
const showConfig = ref(false)
const configNode = ref<SingBoxNode>()
const panelHost = window.location.hostname.replace(/^\[|\]$/g, '')

const certificateOptions = computed(() => certificates.value.map(cert => ({
  label: `${cert.domain} (#${cert.id})`,
  value: cert.id
})))
const certificateDomain = computed(() => certificates.value.find(cert => cert.id === certificateId.value)?.domain || '')
const isReality = computed(() => protocol.value === 'vless')
const connectionHost = computed(() => host.value.trim() || (isReality.value || tlsMode.value === 'self-signed' ? panelHost : ''))
const canDeploy = computed(() => {
  if (isReality.value) return !!connectionHost.value
  if (tlsMode.value === 'existing') return certificateId.value !== null
  return !!(connectionHost.value || serverName.value.trim())
})

function getMessage(error: unknown, fallback: string) {
  const e = error as { response?: { data?: { message?: string } }; message?: string }
  return e?.response?.data?.message || e?.message || fallback
}

async function refreshNodes() {
  const { data } = await singBoxApi.list()
  nodes.value = data.data.nodes
  running.value = data.data.running
  realityServerName.value = data.data.realityServerName
}

async function load() {
  loading.value = true
  errorMessage.value = ''
  try {
    const [certResponse] = await Promise.all([certificateApi.list(), refreshNodes()])
    certificates.value = (certResponse.data.data || []).filter(cert => cert.certFile && cert.keyFile)
    if (!certificateId.value && certificates.value.length === 1) certificateId.value = certificates.value[0].id
  } catch (error) {
    errorMessage.value = getMessage(error, '加载失败')
  } finally {
    loading.value = false
  }
}

async function deploy() {
  if (!canDeploy.value || busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    const selectedTLS = isReality.value ? 'reality' : tlsMode.value
    const { data } = await singBoxApi.deploy({
      protocol: protocol.value,
      tlsMode: selectedTLS,
      certificateId: selectedTLS === 'existing' ? (certificateId.value ?? undefined) : undefined,
      acmeEmail: selectedTLS === 'acme' ? acmeEmail.value.trim() : undefined,
      name: name.value.trim(),
      host: connectionHost.value,
      serverName: (isReality.value ? realitySNI.value : serverName.value).trim(),
      port: port.value ?? 0
    })
    nodes.value = [...nodes.value, data.data]
    running.value = true
    port.value = null
    name.value = ''
    message.success('节点已启动')
    if (data.data.link) openQR(data.data)
    else {
      configNode.value = data.data
      showConfig.value = true
    }
  } catch (error) {
    errorMessage.value = getMessage(error, '部署失败')
  } finally {
    busy.value = false
  }
}

async function remove(id: number) {
  deleting.value = id
  errorMessage.value = ''
  try {
    await singBoxApi.delete(id)
    nodes.value = nodes.value.filter(node => node.id !== id)
    if (!nodes.value.length) running.value = false
    message.success('节点已删除')
  } catch (error) {
    errorMessage.value = getMessage(error, '删除失败')
  } finally {
    deleting.value = undefined
  }
}

async function copy(value: string) {
  const result = await copyTextSmart(value)
  if (result.ok) message.success('已复制')
  else if (result.method === 'manual') message.warning('请在弹窗中手动复制')
  else message.error('复制失败')
}

function openQR(node: SingBoxNode) {
  qrNode.value = node
  showQR.value = true
}

function downloadConfig(node: SingBoxNode) {
  const url = URL.createObjectURL(new Blob([JSON.stringify(node.clientConfig, null, 2)], { type: 'application/json' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `rxui-${node.protocol}-${node.port}.json`
  document.body.appendChild(link)
  link.click()
  link.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

onMounted(async () => {
  await load()
  if (certificateId.value) tlsMode.value = 'existing'
})
</script>

<template>
  <n-space vertical :size="16">
    <n-alert v-if="errorMessage" type="error">{{ errorMessage }}</n-alert>
    <n-card title="快速部署" :segmented="{ content: true }">
      <n-form>
        <div class="deploy-fields">
          <n-form-item label="协议" required>
            <n-select v-model:value="protocol" :options="protocols" />
          </n-form-item>
          <n-form-item v-if="!isReality" label="证书来源">
            <n-select v-model:value="tlsMode" :options="certificateSources" />
          </n-form-item>
          <n-form-item v-if="!isReality && tlsMode === 'existing'" label="TLS 证书" required>
            <n-select v-model:value="certificateId" :options="certificateOptions" placeholder="请选择已导入的证书" />
          </n-form-item>
          <n-form-item v-if="!isReality && tlsMode === 'acme'" label="ACME 邮箱">
            <n-input v-model:value="acmeEmail" placeholder="用于 ACME 账户，选填" />
          </n-form-item>
          <n-form-item label="名称">
            <n-input v-model:value="name" maxlength="128" placeholder="留空自动命名" />
          </n-form-item>
          <n-form-item label="连接地址">
            <n-input v-model:value="host" :placeholder="isReality || tlsMode === 'self-signed' ? panelHost : tlsMode === 'existing' ? (certificateDomain || '留空使用证书域名') : '请输入域名或公网 IP'" />
          </n-form-item>
          <n-form-item :label="isReality ? 'REALITY SNI' : 'TLS SNI'">
            <n-input v-if="isReality" v-model:value="realitySNI" :placeholder="realityServerName" />
            <n-input v-else v-model:value="serverName" :placeholder="tlsMode === 'existing' ? (certificateDomain || '留空使用证书域名') : '留空使用连接地址'" />
          </n-form-item>
          <n-form-item label="端口">
            <n-input-number v-model:value="port" :min="1" :max="65535" :precision="0" placeholder="留空分配空闲端口" />
          </n-form-item>
        </div>
        <n-alert v-if="!isReality && tlsMode === 'acme'" type="info" class="tls-help">
          证书地址需要指向本机，并允许公网访问 TCP 80，供 ACME 签发和续期验证。
        </n-alert>
        <n-space align="center">
          <n-button type="primary" :loading="busy" :disabled="loading || !canDeploy || !!deleting" @click="deploy">部署节点</n-button>
          <router-link v-if="!isReality && tlsMode === 'existing' && !certificates.length && !loading" to="/certificates">导入 TLS 证书</router-link>
        </n-space>
      </n-form>
    </n-card>
    <n-card title="sing-box 节点" :segmented="{ content: true }">
      <template #header-extra>
        <n-space align="center">
          <n-tag size="small" :type="running ? 'success' : 'default'">{{ running ? '运行中' : '已停止' }}</n-tag>
          <n-button size="small" :loading="loading" :disabled="busy || !!deleting" @click="load">刷新</n-button>
        </n-space>
      </template>
      <div v-if="nodes.length" class="node-table">
        <n-table :bordered="false">
          <thead><tr><th>名称</th><th>协议</th><th>地址与端口</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="node in nodes" :key="node.id">
              <td>{{ node.name }}</td>
              <td>{{ protocols.find(item => item.value === node.protocol)?.label }}</td>
              <td>{{ node.host }} · {{ node.port }}</td>
              <td>
                <n-space>
                  <n-button v-if="node.link" size="small" @click="copy(node.link)">复制链接</n-button>
                  <n-button v-if="node.link" size="small" @click="openQR(node)">二维码</n-button>
                  <n-button size="small" @click="downloadConfig(node)">下载客户端配置</n-button>
                  <n-button size="small" @click="copy(JSON.stringify(node.clientOutbound, null, 2))">复制出站 JSON</n-button>
                  <n-popconfirm positive-text="删除节点" negative-text="取消" @positive-click="remove(node.id)">
                    <template #trigger>
                      <n-button size="small" type="error" quaternary :loading="deleting === node.id" :disabled="busy || !!deleting">删除</n-button>
                    </template>
                    删除后该节点将无法连接。
                  </n-popconfirm>
                </n-space>
              </td>
            </tr>
          </tbody>
        </n-table>
      </div>
      <n-empty v-else-if="!loading" description="还没有部署节点" />
    </n-card>
    <QRCodeModal v-if="qrNode?.link" v-model:show="showQR" :title="qrNode.name" :link="qrNode.link" />
    <n-modal v-if="configNode" v-model:show="showConfig" preset="card" :title="configNode.name" style="width: min(440px, 92vw)">
      <n-space vertical>
        <span>客户端配置已包含自签证书。下载后导入 sing-box 客户端即可连接。</span>
        <n-button type="primary" @click="downloadConfig(configNode)">下载客户端配置</n-button>
      </n-space>
    </n-modal>
  </n-space>
</template>

<style scoped>
.deploy-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr));
  column-gap: 16px;
}

.deploy-fields :deep(.n-input-number) {
  width: 100%;
}

.node-table {
  overflow-x: auto;
}
.node-table .n-table { min-width: 720px; }

.tls-help {
  margin-bottom: 12px;
}
</style>
