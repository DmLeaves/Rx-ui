# Rx-ui

基于 x-ui 重构的轻量级 Xray / sing-box 面板，采用 Go + Vue 3 + Naive UI 架构。

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat&logo=vue.js)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

## 项目简介

Rx-ui 提供 Xray 入站管理和基于 sing-box 的多协议快速部署。

## 功能

- 入站管理：VMess / VLESS / Trojan / Shadowsocks
- 客户端管理：按 Inbound 维护客户端
- 流量统计：基于 Xray StatsService
- 仪表盘：状态与总流量展示
- 证书管理：文件路径导入 / 证书内容导入
- ACME 自动续签：基于 Lego（支持手动续签与自动检查）
- Xray 管理：启动 / 停止 / 重启 / 状态
- 订阅与二维码：链接生成与分享
- 防火墙管理：规则自动 Reconcile
- 快速部署：VLESS + REALITY、Hysteria2、TUIC、AnyTLS，支持网页和签名控制接口

## 展示图

仪表盘显示 CPU、内存、平均负载、入站总流量和服务状态。刷新间隔可选 10、30、60 秒或手动刷新。切到后台时暂停自动轮询。事件日志按时间倒序显示最近 80 条，支持级别和文字筛选。服务状态读取失败时可重试，旧数据不会被清空。

入站和客户端列表支持搜索、状态筛选、按流量或到期时间排序。手机上点击左上角打开导航，列表自动切换为单项卡片。客户端列表隐藏凭据，可在编辑窗口查看。

![Rx-ui 展示图 1](docs/screenshots/showcase-1.jpg)

![Rx-ui 展示图 2](docs/screenshots/showcase-2.jpg)

## 部署方法

### 方式一：一键安装（推荐）

支持 systemd 和 Alpine/OpenRC，安装时会自动检测服务管理器。

```bash
bash <(curl -Ls https://raw.githubusercontent.com/DmLeaves/Rx-ui/main/install.sh)
```

安装后使用：

```bash
Rx-ui
```

常用命令：

```bash
Rx-ui start
Rx-ui stop
Rx-ui restart
Rx-ui status
Rx-ui log
Rx-ui update
Rx-ui uninstall
```

通过菜单「修改面板端口」或「重置管理员账号/密码」保存成功后，服务会自动重启一次。网页版修改端口会直接切换面板监听，网页修改密码保存后即生效。

### 无面板部署并登记到 RXControl

在 RXControl 的「节点设置」生成登记令牌后，以 root 在节点服务器运行独立安装脚本。脚本只安装一个 sing-box 进程，默认创建 Hysteria2 入站，确认端口监听后把分享链接登记到 RXControl。

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/DmLeaves/Rx-ui/main/install-core.sh) \
  --control https://sub.example.com
```

脚本会询问登记令牌、节点协议、客户端连接地址、监听端口和 TLS SNI。首次部署的监听端口默认在 20001–65535 中随机选取一个可用端口，重新部署时默认沿用已保存的端口。SNI 可直接回车，也可用 `--sni` 指定。重新部署同一协议时会优先使用上次保存的 SNI。若 VPS 使用独立公网地址或端口转发，请用 `--host` 和 `--public-port` 指定客户端实际连接的地址和端口，并放行相应的公网端口。

| `--protocol` | 传输 | 首次部署留空 SNI |
| --- | --- | --- |
| `hysteria2`（默认） | UDP | 自签证书使用 `tls`，分享链接带证书指纹。传入已有证书时从证书选取名称。 |
| `vless` | 原生 TCP + Vision | 使用 `www.microsoft.com`，自动生成 REALITY 密钥和 Short ID。自定义 SNI 应为支持 TLS 1.3、节点服务器能通过 TCP 443 访问的域名。 |
| `anytls`、`tuic` | TCP、UDP | 通过 `--cert` 和 `--key` 提供受信任的证书链和私钥。SNI 优先用匹配证书的客户端地址，否则使用证书中的名称。若只有通配符证书且客户端地址不匹配，请填写证书覆盖的具体域名。 |

无人值守可把令牌预置在 `RXCONTROL_TOKEN`，或传 `--authorization`（支持 `Bearer TOKEN`）。使用 `--protocol` 可跳过协议询问。`--start auto` 优先选择可用的 systemd 或 OpenRC，容器可指定 `--start background`，后台模式随容器和主机停止而结束。用 `--help` 查看端口、名称、登记编号和标签等参数。

重复安装会保留登记编号，并在同一协议下复用凭据。登记令牌只用于当次上报。若服务已启动但上报失败，修正令牌或地址后可用 `--report-only` 重试。节点配置保存在 `/etc/rxui-core`，systemd 或 OpenRC 服务名为 `rxui-core`。内核默认内存软目标为 `32MiB`，可通过 `RXUI_CORE_GOMEMLIMIT` 调整。

若在 RXControl 勾选「链式代理部署」，生成的两条命令会分别附带 `--chain-id <链编号>` 与 `--chain-role relay`（中间节点）或 `--chain-role exit`（落地节点）。两条命令在各自服务器上执行的先后顺序不限：两边都会向 RXControl 登记节点，中间节点通过 `rxui-core-chain` 守护服务自动拉取并同步落地节点出站配置，建立 `客户端 → 中间节点 → 落地节点` 的链式转发；如需恢复为普通单节点，可加 `--no-chain` 重新运行。

### 方式二：直接运行二进制

```bash
wget https://github.com/DmLeaves/Rx-ui/releases/latest/download/rx-ui-linux-amd64.tar.gz
tar -xzf rx-ui-linux-amd64.tar.gz
./rx-ui-linux-amd64
```

默认访问地址：

```text
http://<服务器IP>:54321
```

默认账号：

- 用户名：`admin`
- 密码：`admin123`

### 方式三：源码构建

前端源文件在 `web/src`。修改后须重新构建并同步 `internal/web/dist`，Go 可执行文件直接嵌入此目录。已有 Node.js 依赖时，在 `web` 内运行 `npm run build` 后可执行 `python tests/workspace_ui.py` 进行离线界面测试（Python 3.10+、Playwright、Chromium）。测试拦截全部请求并模拟面板响应，覆盖导航、主题、仪表盘故障恢复、操作确认和移动端布局。设定 `UI_CHROMIUM_CHANNEL=chrome` 可选用本机 Chrome，`UI_DIST` 则可指定待测构建目录。

```bash
git clone https://github.com/DmLeaves/Rx-ui.git
cd Rx-ui

cd web && npm install && npm run build && cd ..
cp -r web/dist internal/web/

go build -o rx-ui .
./rx-ui
```

### 128 MiB Linux 主机部署

一键安装先询问内核模式。选择 `sing-box` 后，快速部署的四种协议由一个 sing-box 进程运行。默认 `hybrid` 会继续运行已有 Xray 入站，并保留这些入站的客户端订阅和流量统计。要切换到单内核，可先在快速部署中创建新节点并更新客户端。

面板、sing-box 和 Xray 的默认内存软目标分别为 `24 MiB`、`32 MiB` 和 `48 MiB`。输入正整数可自定义 MiB 数值，输入 `off` 可关闭该进程的软目标。再次运行安装脚本时，回车采用保存的模式和数值。无人值守可用 `RX_UI_CORE_MODE`、`RX_UI_PANEL_MEM_MIB`、`RX_UI_SING_BOX_MEM_MIB` 和 `RX_UI_XRAY_MEM_MIB` 预设。已有安装也可以用同样的方式切回 `hybrid`。

建议使用预编译的 Linux 二进制，避免在目标主机上运行 Go 或 Node.js 构建。手动安装 systemd 服务时，可运行 `sudo systemctl edit rx-ui`，加入以下配置后用 `sudo systemctl restart rx-ui` 重启服务。手动配置的同名环境变量优先于安装脚本生成的配置。

```ini
[Service]
Environment="RXUI_XRAY_DISABLED=1" "GOMEMLIMIT=24MiB" "RXUI_SING_BOX_GOMEMLIMIT=32MiB"
```

以上 systemd 示例启用 sing-box 单内核。操作系统、文件缓存、并发连接和证书续签也会占用内存。部署后可用 `systemctl show rx-ui -p MemoryCurrent -p MemoryPeak` 查看服务进程组的占用，并用实际连接数和协议验证峰值。

### 快速部署

在 **快速部署** 选择协议，端口留空会自动分配，凭据自动生成。Hysteria2 和 TUIC 使用 UDP，AnyTLS 和 VLESS + REALITY 使用 TCP。若主机另有云安全组，还需放行对应协议和端口。

- **VLESS + REALITY** 使用 TCP 和 Vision。连接地址填客户端可访问的服务器域名或 IP。SNI 留空使用 `www.microsoft.com`，也可填写服务器能通过 TCP 443 访问、支持 TLS 1.3 的 HTTPS 域名。部署后可复制分享链接、扫描二维码或下载客户端 JSON。

Hysteria2、TUIC 和 AnyTLS 可选择以下证书来源。

- **自动生成自签证书**。填写客户端可访问的域名或 IP，或采用当前面板地址。Hysteria2 可直接复制带 `pinSHA256` 证书指纹的分享链接，或扫描二维码。所有协议均可下载包含信任证书的客户端 JSON 并导入 sing-box。自签证书有效期为一年。
- **ACME 自动签发**。输入指向本机的域名或公网 IP，邮箱选填。sing-box 使用 HTTP-01 申请并续期，公网需能访问 TCP 80。签发成功后可复制链接或二维码，证书数据保存在 `data/sing-box-acme`。
- **使用已有证书**。在证书管理中导入证书，部署时直接选择。连接地址和 SNI 默认使用证书域名。

AI 通过现有的 Ed25519 控制接口部署。先读取 `/api/v1/control/manifest`，再通过 `/api/v1/control/exec` 调用 `singbox.deploy`，并提供 `requestId` 供重试使用。

```json
{
  "requestId": "deploy-hy2-001",
  "action": "singbox.deploy",
  "params": { "protocol": "hysteria2", "tlsMode": "self-signed", "host": "node.example.com" }
}
```

`protocol` 也可为 `tuic`、`anytls` 或 `vless`。部署 VLESS 时提供 `host` 即可，`serverName` 可选。选择 `acme` 时可传 `acmeEmail`，选择 `existing` 时用 `cert.list` 获取 `certificateId`。动作返回实际端口、完整客户端配置 `clientConfig` 和出站配置 `clientOutbound`。Hysteria2 自签证书、REALITY 和公信证书模式也提供分享链接。可通过 `singbox.list` 查询运行状态，并通过 `singbox.delete` 删除节点。分享链接和配置内含节点凭据。

首次部署时，Linux amd64 和 arm64 会自动下载并校验对应 glibc 或 musl 环境的 sing-box。已有二进制可用 `RXUI_SING_BOX_BIN` 指定绝对路径。快速部署节点共用一个进程，删除最后一个节点后该进程退出。

## 致谢

- [x-ui](https://github.com/vaxilu/x-ui)
- [Xray-core](https://github.com/XTLS/Xray-core)
- [Naive UI](https://www.naiveui.com/)

## 许可证

MIT License
