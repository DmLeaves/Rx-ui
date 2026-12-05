# Rx-ui

基于 x-ui 重构的轻量级 Xray 面板，采用 Go + Vue 3 + Naive UI 架构。

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat&logo=vue.js)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

## 项目简介

Rx-ui 提供 Xray 的可视化管理能力，目标是简单、轻量、易部署。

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

## 展示图

![Rx-ui 展示图 1](docs/screenshots/showcase-1.jpg)

![Rx-ui 展示图 2](docs/screenshots/showcase-2.jpg)

## 部署方法

### 方式一：一键安装（推荐）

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

```bash
git clone https://github.com/DmLeaves/Rx-ui.git
cd Rx-ui

cd web && npm install && npm run build && cd ..
cp -r web/dist internal/web/

go build -o rx-ui .
./rx-ui
```

### 128 MiB Linux 主机部署

一键安装会分别询问 Rx-ui 面板和 Xray 的内存软目标。首次安装时，回车采用 `24 MiB` 和 `48 MiB`。输入正整数可自定义 MiB 数值，输入 `off` 可关闭该进程的软目标。再次运行安装脚本时，回车采用上次保存的值。

无人值守安装会自动采用已有值或首次安装默认值。可用 `RX_UI_PANEL_MEM_MIB` 和 `RX_UI_XRAY_MEM_MIB` 预设数值，例如 `RX_UI_PANEL_MEM_MIB=24 RX_UI_XRAY_MEM_MIB=48 bash ./install.sh`。

建议使用预编译的 Linux 二进制，避免在目标主机上运行 Go 或 Node.js 构建。手动安装 systemd 服务时，可运行 `sudo systemctl edit rx-ui`，加入以下配置后用 `sudo systemctl restart rx-ui` 重启服务。手动配置的同名环境变量优先于安装脚本生成的配置。

```ini
[Service]
Environment="GOMEMLIMIT=24MiB" "RXUI_XRAY_GOMEMLIMIT=48MiB"
```

这两个值分别是 Rx-ui 和其启动的 Xray 的 Go 内存软目标。操作系统、文件缓存、并发连接和证书续签也会占用内存。部署后可用 `systemctl show rx-ui -p MemoryCurrent -p MemoryPeak` 查看服务进程组的占用，并用实际连接数和协议验证峰值。

## 致谢

- [x-ui](https://github.com/vaxilu/x-ui)
- [Xray-core](https://github.com/XTLS/Xray-core)
- [Naive UI](https://www.naiveui.com/)

## 许可证

MIT License
