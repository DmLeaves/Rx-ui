#!/usr/bin/env bash
set -e

red='\033[0;31m'
green='\033[0;32m'
yellow='\033[0;33m'
plain='\033[0m'

[[ $EUID -ne 0 ]] && echo -e "${red}错误:${plain} 请使用 root 运行安装脚本" && exit 1

APP_DIR="/usr/local/rx-ui"
SERVICE_NAME="rx-ui"
REPO="${RX_UI_REPO:-DmLeaves/Rx-ui}"
TAG="${RX_UI_TAG:-latest}"
SKIP_SYSTEMD="${RX_UI_SKIP_SYSTEMD:-0}"
INSTALL_VERSION="$TAG"

if [[ -d /run/systemd/system ]] && command -v systemctl >/dev/null; then
  SERVICE_MANAGER=systemd
elif command -v rc-service >/dev/null && command -v rc-update >/dev/null && command -v supervise-daemon >/dev/null; then
  SERVICE_MANAGER=openrc
elif [[ "$SKIP_SYSTEMD" == "1" ]]; then
  SERVICE_MANAGER=systemd
else
  echo '未检测到可用的 systemd 或 OpenRC。' >&2
  exit 1
fi

if [[ "$SERVICE_MANAGER" == "openrc" ]]; then
  SERVICE_FILE="/etc/init.d/${SERVICE_NAME}"
  MEMORY_CONFIG="/etc/conf.d/${SERVICE_NAME}"
  SERVICE_SOURCE=rx-ui.openrc
  SERVICE_MODE=755
else
  SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}.service"
  MEMORY_CONFIG="/etc/systemd/system/${SERVICE_NAME}.service.d/20-rx-ui-memory.conf"
  SERVICE_SOURCE=rx-ui.service
  SERVICE_MODE=644
fi

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) echo -e "${red}不支持的架构: ${arch}${plain}"; exit 1 ;;
esac

saved_setting() {
  [[ -f "$MEMORY_CONFIG" ]] || return 0
  if [[ "$SERVICE_MANAGER" == "openrc" ]]; then
    sed -n "s/^export ${1}=\"\([^\"]*\)\"$/\1/p" "$MEMORY_CONFIG"
  else
    sed -n "s/^Environment=\"${1}=\([^\"]*\)\"$/\1/p" "$MEMORY_CONFIG"
  fi
}

valid_memory_target() {
  [[ "$1" == "off" || "$1" =~ ^[1-9][0-9]{0,11}$ ]]
}

read_memory_target() {
  local label="$1" env_name="$2" setting="$3" default_mib="$4" saved value

  saved=$(saved_setting "$setting")
  saved=${saved%MiB}
  if valid_memory_target "$saved"; then
    default_mib="$saved"
  fi

  value=${!env_name-}
  if [[ -n "$value" ]]; then
    if ! valid_memory_target "$value"; then
      printf '%s 须填正整数（MiB）或 off。\n' "$env_name" >&2
      return 1
    fi
  elif [[ -t 0 ]]; then
    while true; do
      printf '%s（MiB，off 关闭）[默认 %s]: ' "$label" "$default_mib" >&2
      IFS= read -r value || value=''
      value=${value:-$default_mib}
      if valid_memory_target "$value"; then
        break
      fi
      printf '请输入正整数或 off。\n' >&2
    done
  else
    value="$default_mib"
  fi

  if [[ "$value" != "off" ]]; then
    value="${value}MiB"
  fi
  printf '%s\n' "$value"
}

read_core_mode() {
  local default_mode=hybrid value
  if [[ "$(saved_setting RXUI_XRAY_DISABLED)" == "1" ]]; then
    default_mode=sing-box
  fi

  value=${RX_UI_CORE_MODE:-}
  if [[ -z "$value" && -t 0 ]]; then
    while true; do
      printf '内核模式（sing-box 仅运行快速部署节点，hybrid 继续运行已有 Xray 入站）[默认 %s]: ' "$default_mode" >&2
      IFS= read -r value || value=''
      if [[ -z "$value" || "$value" == "sing-box" || "$value" == "hybrid" ]]; then
        break
      fi
      printf '请输入 sing-box 或 hybrid。\n' >&2
    done
  fi
  case "${value:-$default_mode}" in
    sing-box|hybrid) printf '%s\n' "${value:-$default_mode}" ;;
    *) printf '内核模式须填 sing-box 或 hybrid。\n' >&2; return 1 ;;
  esac
}

CORE_MODE=$(read_core_mode)
PANEL_MEMORY=$(read_memory_target 'Rx-ui 面板内存软目标' RX_UI_PANEL_MEM_MIB GOMEMLIMIT 24)
SING_BOX_MEMORY=$(read_memory_target 'sing-box 内存软目标' RX_UI_SING_BOX_MEM_MIB RXUI_SING_BOX_GOMEMLIMIT 32)
if [[ "$CORE_MODE" == "hybrid" ]]; then
  XRAY_MEMORY=$(read_memory_target 'Xray 内存软目标' RX_UI_XRAY_MEM_MIB RXUI_XRAY_GOMEMLIMIT 48)
else
  XRAY_MEMORY=$(read_memory_target 'Xray 内存软目标' RX_UI_XRAY_MEM_MIB RXUI_XRAY_GOMEMLIMIT 48 </dev/null)
fi

# 小内存自动创建 swap
setup_swap() {
  local mem_kb=$(grep MemTotal /proc/meminfo | awk '{print $2}')
  local mem_mb=$((mem_kb / 1024))
  local swap_kb=$(grep SwapTotal /proc/meminfo | awk '{print $2}')
  
  # 内存 < 512MB 且没有 swap
  if [[ $mem_mb -lt 512 ]] && [[ $swap_kb -eq 0 ]]; then
    # 检测容器环境（OpenVZ/LXC 不支持 swap）
    if [[ -f /proc/user_beancounters ]] || grep -q "container=lxc" /proc/1/environ 2>/dev/null || \
       grep -q "docker\|lxc\|kubepods" /proc/1/cgroup 2>/dev/null; then
      echo -e "${yellow}检测到容器环境，跳过 swap 创建（容器通常不支持 swap）${plain}"
      return
    fi
    
    echo -e "${yellow}检测到小内存 (${mem_mb}MB) 且无 swap，正在创建 256MB swap...${plain}"
    
    local swapfile="/swapfile"
    if [[ -f "$swapfile" ]]; then
      echo -e "${yellow}swap 文件已存在，跳过创建${plain}"
      return
    fi
    
    # 创建 swap 文件
    dd if=/dev/zero of="$swapfile" bs=1M count=256 status=progress 2>/dev/null || \
    dd if=/dev/zero of="$swapfile" bs=1M count=256
    chmod 600 "$swapfile"
    mkswap "$swapfile"
    
    # swapon 可能因权限/虚拟化限制失败
    if ! swapon "$swapfile" 2>/dev/null; then
      echo -e "${yellow}swap 启用失败（可能是虚拟化限制），已跳过${plain}"
      rm -f "$swapfile"
      return
    fi
    
    # 写入 fstab 持久化
    if ! grep -q "$swapfile" /etc/fstab; then
      echo "$swapfile none swap sw 0 0" >> /etc/fstab
    fi
    
    echo -e "${green}swap 创建成功 (256MB)${plain}"
  fi
}

setup_swap

if [[ "$TAG" == "latest" ]]; then
  echo -e "${green}下载 Rx-ui latest (${arch})...${plain}"
  INSTALL_VERSION=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n1)
  [[ -z "$INSTALL_VERSION" ]] && INSTALL_VERSION="latest"
else
  echo -e "${green}下载 Rx-ui ${TAG} (${arch})...${plain}"
fi

SCRIPT_REF="$INSTALL_VERSION"
if [[ "$INSTALL_VERSION" == "latest" ]]; then
  SCRIPT_REF=main
  ASSET_URL="https://github.com/${REPO}/releases/latest/download/rx-ui-linux-${arch}.tar.gz"
else
  ASSET_URL="https://github.com/${REPO}/releases/download/${INSTALL_VERSION}/rx-ui-linux-${arch}.tar.gz"
fi

# Download and unpack before changing files or stopping a running service.
mkdir -p /usr/local
stage=$(mktemp -d /usr/local/.rx-ui-install.XXXXXX)
trap 'rm -rf -- "$stage"' EXIT
script_base="https://raw.githubusercontent.com/${REPO}/${SCRIPT_REF}"
curl -fsSL --retry 2 -o "$stage/asset.tar.gz" "$ASSET_URL"
curl -fsSL --retry 2 -o "$stage/service" "$script_base/$SERVICE_SOURCE"
curl -fsSL --retry 2 -o "$stage/Rx-ui" "$script_base/Rx-ui.sh"
tar -xzf "$stage/asset.tar.gz" -C "$stage"
if [[ -f "$stage/rx-ui" ]]; then
  panel_binary="$stage/rx-ui"
elif [[ -f "$stage/rx-ui-linux-${arch}" ]]; then
  panel_binary="$stage/rx-ui-linux-${arch}"
else
  echo '安装包中缺少 Rx-ui 可执行文件。' >&2
  exit 1
fi
chmod 755 "$panel_binary"

if [[ -d "$APP_DIR" ]]; then
  echo '检测到旧版本，保留 data/ 并升级。'
fi
if [[ "$SKIP_SYSTEMD" != "1" && -f "$SERVICE_FILE" ]]; then
  if [[ "$SERVICE_MANAGER" == "openrc" ]]; then
    rc-service --ifstarted "$SERVICE_NAME" stop
  else
    systemctl stop "$SERVICE_NAME"
  fi
fi
mkdir -p "$APP_DIR" "${SERVICE_FILE%/*}"
if [[ -x "$APP_DIR/rx-ui" && "$(cat "$APP_DIR/VERSION" 2>/dev/null || true)" != "$INSTALL_VERSION" ]]; then
  rm -f "$APP_DIR/bin/xray" "$APP_DIR/bin/sing-box" "$APP_DIR/bin/sing-box-musl"
fi
mv -f "$panel_binary" "$APP_DIR/rx-ui"
echo "$INSTALL_VERSION" > "$APP_DIR/VERSION"
install -m "$SERVICE_MODE" "$stage/service" "$SERVICE_FILE"
install -m 755 "$stage/Rx-ui" /usr/bin/Rx-ui
ln -sf /usr/bin/Rx-ui /usr/bin/rx-ui

install_memory_settings() {
  local tmp xray_disabled=0
  [[ "$CORE_MODE" == "sing-box" ]] && xray_disabled=1
  mkdir -p "${MEMORY_CONFIG%/*}"
  tmp=$(mktemp "${MEMORY_CONFIG}.XXXXXX")
  if ! {
    if [[ "$SERVICE_MANAGER" == "systemd" ]]; then
      printf '[Service]\nEnvironment="GOMEMLIMIT=%s"\nEnvironment="RXUI_SING_BOX_GOMEMLIMIT=%s"\nEnvironment="RXUI_XRAY_GOMEMLIMIT=%s"\nEnvironment="RXUI_XRAY_DISABLED=%s"\n' \
        "$PANEL_MEMORY" "$SING_BOX_MEMORY" "$XRAY_MEMORY" "$xray_disabled"
    else
      printf 'export GOMEMLIMIT="%s"\nexport RXUI_SING_BOX_GOMEMLIMIT="%s"\nexport RXUI_XRAY_GOMEMLIMIT="%s"\nexport RXUI_XRAY_DISABLED="%s"\n' \
        "$PANEL_MEMORY" "$SING_BOX_MEMORY" "$XRAY_MEMORY" "$xray_disabled"
    fi
  } > "$tmp" || ! chmod 644 "$tmp" || ! mv -f "$tmp" "$MEMORY_CONFIG"; then
    rm -f "$tmp"
    return 1
  fi
}

install_memory_settings

if [[ "$SKIP_SYSTEMD" == "1" ]]; then
  echo -e "${yellow}跳过服务启动（RX_UI_SKIP_SYSTEMD=1）${plain}"
elif [[ "$SERVICE_MANAGER" == "openrc" ]]; then
  rc-update add "$SERVICE_NAME" default
  rc-service "$SERVICE_NAME" start
else
  systemctl daemon-reload
  systemctl enable ${SERVICE_NAME}
  systemctl restart ${SERVICE_NAME}
fi

echo -e "${green}安装完成${plain}"
echo "------------------------------------------"
echo "命令行菜单: Rx-ui"
echo "服务名称: ${SERVICE_NAME} (${SERVICE_MANAGER})"
echo "内核模式: ${CORE_MODE}"
echo "内存软目标: Rx-ui ${PANEL_MEMORY}，sing-box ${SING_BOX_MEMORY}"
[[ "$CORE_MODE" == "hybrid" ]] && echo "Xray 内存软目标: ${XRAY_MEMORY}"
echo "常用命令:"
echo "  Rx-ui status"
echo "  Rx-ui set-port"
echo "  Rx-ui reset-admin"
echo "  Rx-ui update"
echo "------------------------------------------"
